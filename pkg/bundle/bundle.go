package bundle

import (
	"archive/tar"
	"compress/gzip"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/google/go-containerregistry/pkg/crane"
	"github.com/google/go-containerregistry/pkg/name"
	"github.com/yourusername/kubectl-cargo/pkg/util"
	"helm.sh/helm/v3/pkg/chart/loader"
	"sigs.k8s.io/yaml"
)

type Bundler struct{}

func NewBundler() *Bundler {
	return &Bundler{}
}

type BundleMetadata struct {
	APIVersion string            `json:"apiVersion"`
	Kind       string            `json:"kind"`
	Metadata   MetadataInfo      `json:"metadata"`
	Spec       BundleSpec        `json:"spec"`
}

type MetadataInfo struct {
	Name    string    `json:"name"`
	Version string    `json:"version"`
	Created time.Time `json:"created"`
}

type BundleSpec struct {
	Images []string  `json:"images"`
	Chart  ChartInfo `json:"chart"`
}

type ChartInfo struct {
	Name    string `json:"name"`
	Version string `json:"version"`
}

func (b *Bundler) CreateBundle(chartPath, outputPath string) error {
	// Create temporary working directory
	workDir, err := os.MkdirTemp("", "airgap-bundle-*")
	if err != nil {
		return fmt.Errorf("failed to create temp directory: %w", err)
	}
	defer os.RemoveAll(workDir)

	bundleDir := filepath.Join(workDir, "bundle")
	if err := os.MkdirAll(bundleDir, 0755); err != nil {
		return err
	}

	// 1. Load Helm chart and extract images
	fmt.Println("Loading Helm chart...")
	images, chartInfo, err := b.extractImagesFromChart(chartPath)
	if err != nil {
		return fmt.Errorf("failed to extract images from chart: %w", err)
	}

	if len(images) == 0 {
		return fmt.Errorf("no images found in chart")
	}

	fmt.Printf("Found %d container images\n", len(images))

	// 2. Copy chart to bundle
	fmt.Println("Copying Helm chart...")
	chartDir := filepath.Join(bundleDir, "chart")
	if err := util.CopyDir(chartPath, chartDir); err != nil {
		return fmt.Errorf("failed to copy chart: %w", err)
	}

	// 3. Pull and save images
	imagesDir := filepath.Join(bundleDir, "images")
	if err := os.MkdirAll(imagesDir, 0755); err != nil {
		return err
	}

	fmt.Println("Pulling container images...")
	for i, img := range images {
		fmt.Printf("  [%d/%d] Pulling %s...\n", i+1, len(images), img)
		
		imageName := sanitizeImageName(img)
		tarPath := filepath.Join(imagesDir, imageName+".tar")
		
		if err := b.pullAndSaveImage(img, tarPath); err != nil {
			return fmt.Errorf("failed to pull image %s: %w", img, err)
		}
	}

	// 4. Create metadata
	fmt.Println("Creating bundle metadata...")
	metadata := BundleMetadata{
		APIVersion: "airgap.k8s.io/v1",
		Kind:       "Bundle",
		Metadata: MetadataInfo{
			Name:    chartInfo.Name,
			Version: chartInfo.Version,
			Created: time.Now(),
		},
		Spec: BundleSpec{
			Images: images,
			Chart:  *chartInfo,
		},
	}

	metadataBytes, err := yaml.Marshal(metadata)
	if err != nil {
		return fmt.Errorf("failed to marshal metadata: %w", err)
	}

	metadataPath := filepath.Join(bundleDir, "metadata.yaml")
	if err := os.WriteFile(metadataPath, metadataBytes, 0644); err != nil {
		return fmt.Errorf("failed to write metadata: %w", err)
	}

	// 5. Create tarball
	fmt.Println("Creating bundle archive...")
	if err := b.createTarball(bundleDir, outputPath); err != nil {
		return fmt.Errorf("failed to create tarball: %w", err)
	}

	return nil
}

func (b *Bundler) extractImagesFromChart(chartPath string) ([]string, *ChartInfo, error) {
	chart, err := loader.Load(chartPath)
	if err != nil {
		return nil, nil, err
	}

	chartInfo := &ChartInfo{
		Name:    chart.Metadata.Name,
		Version: chart.Metadata.Version,
	}

	images := []string{}
	seen := make(map[string]bool)

	// Extract images from values
	images = append(images, findImagesInValues(chart.Values, seen)...)

	// Also check dependencies
	for _, dep := range chart.Dependencies() {
		depImages := findImagesInValues(dep.Values, seen)
		images = append(images, depImages...)
	}

	return images, chartInfo, nil
}

func findImagesInValues(values map[string]interface{}, seen map[string]bool) []string {
	images := []string{}

	var traverse func(v interface{}, path string)
	traverse = func(v interface{}, path string) {
		switch val := v.(type) {
		case map[string]interface{}:
			// Check for image object patterns
			if repo, hasRepo := val["repository"].(string); hasRepo {
				var image string
				
				// Pattern 1: registry/repository:tag
				if registry, hasReg := val["registry"].(string); hasReg {
					repo = registry + "/" + repo
				}
				
				if tag, hasTag := val["tag"].(string); hasTag {
					image = repo + ":" + tag
				} else {
					image = repo + ":latest"
				}
				
				if image != "" && !seen[image] {
					images = append(images, image)
					seen[image] = true
				}
			}
			
			// Recurse into nested maps
			for k, v2 := range val {
				traverse(v2, path+"."+k)
			}
			
		case string:
			// Pattern 2: Direct image string (repo:tag)
			if isImageReference(val) && !seen[val] {
				images = append(images, val)
				seen[val] = true
			}
			
		case []interface{}:
			// Handle arrays
			for i, item := range val {
				traverse(item, fmt.Sprintf("%s[%d]", path, i))
			}
		}
	}

	traverse(values, "")
	return images
}

func isImageReference(s string) bool {
	// Basic heuristic: contains / or : and looks like an image
	if !strings.Contains(s, "/") && !strings.Contains(s, ":") {
		return false
	}
	
	// Try to parse as image reference
	_, err := name.ParseReference(s)
	return err == nil
}

func (b *Bundler) pullAndSaveImage(image, tarPath string) error {
	// Pull image
	img, err := crane.Pull(image)
	if err != nil {
		return err
	}

	// Save to tar file
	return crane.Save(img, image, tarPath)
}

func sanitizeImageName(image string) string {
	// Convert image reference to safe filename
	s := strings.ReplaceAll(image, "/", "_")
	s = strings.ReplaceAll(s, ":", "_")
	return s
}

func (b *Bundler) createTarball(sourceDir, targetPath string) error {
	file, err := os.Create(targetPath)
	if err != nil {
		return err
	}
	defer file.Close()

	gzw := gzip.NewWriter(file)
	defer gzw.Close()

	tw := tar.NewWriter(gzw)
	defer tw.Close()

	return filepath.Walk(sourceDir, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}

		// Get relative path
		relPath, err := filepath.Rel(sourceDir, path)
		if err != nil {
			return err
		}

		// Skip root directory
		if relPath == "." {
			return nil
		}

		// Create tar header
		header, err := tar.FileInfoHeader(info, "")
		if err != nil {
			return err
		}
		header.Name = relPath

		if err := tw.WriteHeader(header); err != nil {
			return err
		}

		// Write file content if not directory
		if !info.IsDir() {
			f, err := os.Open(path)
			if err != nil {
				return err
			}
			defer f.Close()

			if _, err := io.Copy(tw, f); err != nil {
				return err
			}
		}

		return nil
	})
}
