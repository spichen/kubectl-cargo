package install

import (
	"archive/tar"
	"compress/gzip"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/yourusername/kubectl-cargo/pkg/helm"
	"github.com/yourusername/kubectl-cargo/pkg/registry"
	"sigs.k8s.io/yaml"
)

type Options struct {
	BundlePath      string
	Registry        string
	Namespace       string
	ReleaseName     string
	Insecure        bool
	ValuesFiles     []string
	SetValues       []string
	SetStringValues []string
	SetFileValues   []string
	SetJSONValues   []string
	CreateNamespace bool
}

type Installer struct {
	registryClient *registry.Client
}

type BundleMetadata struct {
	APIVersion string `json:"apiVersion"`
	Kind       string `json:"kind"`
	Metadata   struct {
		Name    string `json:"name"`
		Version string `json:"version"`
	} `json:"metadata"`
	Spec struct {
		Images []string `json:"images"`
		Chart  struct {
			Name    string `json:"name"`
			Version string `json:"version"`
		} `json:"chart"`
	} `json:"spec"`
}

func NewInstaller() *Installer {
	return &Installer{
		registryClient: registry.NewClient(),
	}
}

func (i *Installer) Install(opts *Options) error {
	// 1. Extract bundle
	fmt.Println("Extracting bundle...")
	workDir, err := i.extractBundle(opts.BundlePath)
	if err != nil {
		return fmt.Errorf("failed to extract bundle: %w", err)
	}
	defer os.RemoveAll(workDir)

	// 2. Read metadata
	fmt.Println("Reading bundle metadata...")
	metadata, err := i.readMetadata(workDir)
	if err != nil {
		return fmt.Errorf("failed to read metadata: %w", err)
	}

	fmt.Printf("Bundle: %s v%s\n", metadata.Metadata.Name, metadata.Metadata.Version)
	fmt.Printf("Images to push: %d\n\n", len(metadata.Spec.Images))

	// 3. Setup registry authentication
	if err := i.registryClient.SetupAuth(opts.Registry, opts.Insecure); err != nil {
		return fmt.Errorf("failed to setup registry authentication: %w", err)
	}

	// 4. Push images to target registry
	fmt.Println("Pushing images to target registry...")
	imageMapping := make(map[string]string)
	
	for idx, originalImage := range metadata.Spec.Images {
		fmt.Printf("  [%d/%d] Pushing %s...\n", idx+1, len(metadata.Spec.Images), originalImage)
		
		tarPath := filepath.Join(workDir, "images", sanitizeImageName(originalImage)+".tar")
		newImage := i.rewriteImageReference(originalImage, opts.Registry)
		
		if err := i.registryClient.PushImage(tarPath, newImage); err != nil {
			return fmt.Errorf("failed to push image %s: %w", originalImage, err)
		}
		
		imageMapping[originalImage] = newImage
		fmt.Printf("      → %s\n", newImage)
	}

	// 5. Install Helm chart
	fmt.Println("\nInstalling Helm chart...")
	chartPath := filepath.Join(workDir, "chart")
	
	helmOpts := &helm.InstallOptions{
		ChartPath:       chartPath,
		ReleaseName:     opts.ReleaseName,
		Namespace:       opts.Namespace,
		CreateNamespace: opts.CreateNamespace,
		ValuesFiles:     opts.ValuesFiles,
		SetValues:       opts.SetValues,
		SetStringValues: opts.SetStringValues,
		SetFileValues:   opts.SetFileValues,
		SetJSONValues:   opts.SetJSONValues,
		ImageMapping:    imageMapping,
	}

	helmClient := helm.NewClient()
	if err := helmClient.Install(helmOpts); err != nil {
		return fmt.Errorf("failed to install helm chart: %w", err)
	}

	return nil
}

func (i *Installer) extractBundle(bundlePath string) (string, error) {
	// Create temporary directory
	workDir, err := os.MkdirTemp("", "airgap-install-*")
	if err != nil {
		return "", err
	}

	// Open bundle file
	file, err := os.Open(bundlePath)
	if err != nil {
		os.RemoveAll(workDir)
		return "", err
	}
	defer file.Close()

	// Create gzip reader
	gzr, err := gzip.NewReader(file)
	if err != nil {
		os.RemoveAll(workDir)
		return "", err
	}
	defer gzr.Close()

	// Create tar reader
	tr := tar.NewReader(gzr)

	// Extract files
	for {
		header, err := tr.Next()
		if err == io.EOF {
			break
		}
		if err != nil {
			os.RemoveAll(workDir)
			return "", err
		}

		target := filepath.Join(workDir, header.Name)

		switch header.Typeflag {
		case tar.TypeDir:
			if err := os.MkdirAll(target, 0755); err != nil {
				os.RemoveAll(workDir)
				return "", err
			}
		case tar.TypeReg:
			// Create parent directory
			if err := os.MkdirAll(filepath.Dir(target), 0755); err != nil {
				os.RemoveAll(workDir)
				return "", err
			}

			// Create file
			f, err := os.OpenFile(target, os.O_CREATE|os.O_RDWR, os.FileMode(header.Mode))
			if err != nil {
				os.RemoveAll(workDir)
				return "", err
			}

			if _, err := io.Copy(f, tr); err != nil {
				f.Close()
				os.RemoveAll(workDir)
				return "", err
			}
			f.Close()
		}
	}

	return workDir, nil
}

func (i *Installer) readMetadata(workDir string) (*BundleMetadata, error) {
	metadataPath := filepath.Join(workDir, "metadata.yaml")
	data, err := os.ReadFile(metadataPath)
	if err != nil {
		return nil, err
	}

	var metadata BundleMetadata
	if err := yaml.Unmarshal(data, &metadata); err != nil {
		return nil, err
	}

	return &metadata, nil
}

func (i *Installer) rewriteImageReference(original, targetRegistry string) string {
	// Extract image name and tag from original
	parts := strings.Split(original, "/")
	imageName := parts[len(parts)-1]
	
	// Handle tag
	nameTag := strings.Split(imageName, ":")
	name := nameTag[0]
	tag := "latest"
	if len(nameTag) > 1 {
		tag = nameTag[1]
	}

	// Create new reference
	return fmt.Sprintf("%s/%s:%s", strings.TrimSuffix(targetRegistry, "/"), name, tag)
}

func sanitizeImageName(image string) string {
	s := strings.ReplaceAll(image, "/", "_")
	s = strings.ReplaceAll(s, ":", "_")
	return s
}
