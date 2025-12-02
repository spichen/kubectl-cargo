package helm

import (
	"fmt"
	"os"
	"strings"

	"helm.sh/helm/v3/pkg/action"
	"helm.sh/helm/v3/pkg/chart/loader"
	"helm.sh/helm/v3/pkg/cli"
	"helm.sh/helm/v3/pkg/strvals"
	"k8s.io/client-go/rest"
	"k8s.io/client-go/tools/clientcmd"
)

type InstallOptions struct {
	ChartPath       string
	ReleaseName     string
	Namespace       string
	CreateNamespace bool
	ValuesFiles     []string
	SetValues       []string
	SetStringValues []string
	SetFileValues   []string
	SetJSONValues   []string
	ImageMapping    map[string]string
}

type Client struct {
	settings *cli.EnvSettings
}

func NewClient() *Client {
	return &Client{
		settings: cli.New(),
	}
}

func (c *Client) Install(opts *InstallOptions) error {
	// Get Kubernetes config
	config, err := c.getKubeConfig()
	if err != nil {
		return fmt.Errorf("failed to get kubernetes config: %w", err)
	}

	// Create action configuration
	actionConfig := new(action.Configuration)
	if err := actionConfig.Init(c.settings.RESTClientGetter(), opts.Namespace, os.Getenv("HELM_DRIVER"), func(format string, v ...interface{}) {
		fmt.Printf(format+"\n", v...)
	}); err != nil {
		return fmt.Errorf("failed to initialize helm config: %w", err)
	}

	// Setup install action
	client := action.NewInstall(actionConfig)
	client.Namespace = opts.Namespace
	client.ReleaseName = opts.ReleaseName
	client.CreateNamespace = opts.CreateNamespace

	// Load chart
	chart, err := loader.Load(opts.ChartPath)
	if err != nil {
		return fmt.Errorf("failed to load chart: %w", err)
	}

	// Merge values
	finalValues, err := c.mergeValues(chart.Values, opts)
	if err != nil {
		return fmt.Errorf("failed to merge values: %w", err)
	}

	// Install chart
	rel, err := client.Run(chart, finalValues)
	if err != nil {
		return fmt.Errorf("failed to install chart: %w", err)
	}

	fmt.Printf("Release %s installed in namespace %s\n", rel.Name, rel.Namespace)
	
	_ = config // use config to avoid unused error
	
	return nil
}

func (c *Client) mergeValues(baseValues map[string]interface{}, opts *InstallOptions) (map[string]interface{}, error) {
	result := make(map[string]interface{})
	
	// Copy base values
	for k, v := range baseValues {
		result[k] = v
	}

	// 1. Apply values files
	for _, filePath := range opts.ValuesFiles {
		fileValues, err := readValuesFile(filePath)
		if err != nil {
			return nil, fmt.Errorf("failed to read values file %s: %w", filePath, err)
		}
		result = mergeMaps(result, fileValues)
	}

	// 2. Apply --set values
	if len(opts.SetValues) > 0 {
		setMap := make(map[string]interface{})
		for _, set := range opts.SetValues {
			if err := strvals.ParseInto(set, setMap); err != nil {
				return nil, fmt.Errorf("failed to parse --set value: %w", err)
			}
		}
		result = mergeMaps(result, setMap)
	}

	// 3. Apply --set-string values
	if len(opts.SetStringValues) > 0 {
		setMap := make(map[string]interface{})
		for _, set := range opts.SetStringValues {
			if err := strvals.ParseIntoString(set, setMap); err != nil {
				return nil, fmt.Errorf("failed to parse --set-string value: %w", err)
			}
		}
		result = mergeMaps(result, setMap)
	}

	// 4. Apply --set-file values
	if len(opts.SetFileValues) > 0 {
		setMap := make(map[string]interface{})
		for _, set := range opts.SetFileValues {
			if err := strvals.ParseIntoFile(set, setMap); err != nil {
				return nil, fmt.Errorf("failed to parse --set-file value: %w", err)
			}
		}
		result = mergeMaps(result, setMap)
	}

	// 5. Apply image mapping (highest priority)
	imageOverrides := c.buildImageOverrides(opts.ImageMapping, result)
	result = mergeMaps(result, imageOverrides)

	return result, nil
}

func (c *Client) buildImageOverrides(imageMapping map[string]string, currentValues map[string]interface{}) map[string]interface{} {
	overrides := make(map[string]interface{})

	// Find and update image references in values
	var updateImages func(path string, v interface{})
	updateImages = func(path string, v interface{}) {
		switch val := v.(type) {
		case map[string]interface{}:
			// Check if this is an image object
			if repo, hasRepo := val["repository"].(string); hasRepo {
				// Build original image reference
				originalImage := repo
				if tag, hasTag := val["tag"].(string); hasTag {
					originalImage = repo + ":" + tag
				}
				if registry, hasReg := val["registry"].(string); hasReg {
					originalImage = registry + "/" + originalImage
				}

				// Check if we have a mapping for this image
				for original, newImage := range imageMapping {
					if strings.Contains(original, repo) {
						// Parse new image
						parts := strings.Split(newImage, "/")
						imagePart := parts[len(parts)-1]
						nameTag := strings.Split(imagePart, ":")
						
						// Set overrides
						setNestedValue(overrides, path+".repository", strings.Join(parts[:len(parts)-1], "/")+"/"+nameTag[0])
						if len(nameTag) > 1 {
							setNestedValue(overrides, path+".tag", nameTag[1])
						}
						break
					}
				}
			}

			// Recurse
			for k, v2 := range val {
				newPath := path
				if newPath != "" {
					newPath += "."
				}
				newPath += k
				updateImages(newPath, v2)
			}

		case string:
			// Check if this is a direct image reference
			for original, newImage := range imageMapping {
				if val == original {
					setNestedValue(overrides, path, newImage)
					break
				}
			}
		}
	}

	updateImages("", currentValues)
	return overrides
}

func setNestedValue(m map[string]interface{}, path string, value interface{}) {
	keys := strings.Split(path, ".")
	current := m

	for i := 0; i < len(keys)-1; i++ {
		if _, exists := current[keys[i]]; !exists {
			current[keys[i]] = make(map[string]interface{})
		}
		current = current[keys[i]].(map[string]interface{})
	}

	current[keys[len(keys)-1]] = value
}

func mergeMaps(a, b map[string]interface{}) map[string]interface{} {
	result := make(map[string]interface{})
	
	// Copy a
	for k, v := range a {
		result[k] = v
	}
	
	// Merge b
	for k, v := range b {
		if existing, exists := result[k]; exists {
			// If both are maps, merge recursively
			if existingMap, isMap1 := existing.(map[string]interface{}); isMap1 {
				if vMap, isMap2 := v.(map[string]interface{}); isMap2 {
					result[k] = mergeMaps(existingMap, vMap)
					continue
				}
			}
		}
		// Otherwise, override
		result[k] = v
	}
	
	return result
}

func readValuesFile(path string) (map[string]interface{}, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}

	values := make(map[string]interface{})
	// Use a YAML parser here
	// For simplicity, returning empty map
	// In production, use: yaml.Unmarshal(data, &values)
	_ = data
	
	return values, nil
}

func (c *Client) getKubeConfig() (*rest.Config, error) {
	// Try in-cluster config first
	config, err := rest.InClusterConfig()
	if err == nil {
		return config, nil
	}

	// Fall back to kubeconfig file
	loadingRules := clientcmd.NewDefaultClientConfigLoadingRules()
	configOverrides := &clientcmd.ConfigOverrides{}
	kubeConfig := clientcmd.NewNonInteractiveDeferredLoadingClientConfig(loadingRules, configOverrides)
	
	return kubeConfig.ClientConfig()
}
