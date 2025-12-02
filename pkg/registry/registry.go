package registry

import (
	"fmt"
	"os"

	"github.com/google/go-containerregistry/pkg/authn"
	"github.com/google/go-containerregistry/pkg/crane"
	"github.com/google/go-containerregistry/pkg/v1/remote"
)

type Client struct {
	options []crane.Option
}

func NewClient() *Client {
	return &Client{
		options: []crane.Option{},
	}
}

func (c *Client) SetupAuth(registry string, insecure bool) error {
	// Setup authentication
	auth, err := c.getAuth()
	if err != nil {
		return fmt.Errorf("failed to get authentication: %w", err)
	}

	c.options = append(c.options, crane.WithAuth(auth))

	// Handle insecure registries
	if insecure {
		c.options = append(c.options, crane.Insecure)
	}

	return nil
}

func (c *Client) getAuth() (authn.Authenticator, error) {
	// Try environment variables first
	username := os.Getenv("REGISTRY_USERNAME")
	password := os.Getenv("REGISTRY_PASSWORD")

	if username != "" && password != "" {
		fmt.Println("Using credentials from environment variables")
		return &authn.Basic{
			Username: username,
			Password: password,
		}, nil
	}

	// Fall back to Docker config
	fmt.Println("Using credentials from Docker config")
	return authn.DefaultKeychain, nil
}

func (c *Client) PushImage(tarPath, targetImage string) error {
	// Load image from tar
	img, err := crane.Load(tarPath, c.options...)
	if err != nil {
		return fmt.Errorf("failed to load image from tar: %w", err)
	}

	// Push to registry
	if err := crane.Push(img, targetImage, c.options...); err != nil {
		return fmt.Errorf("failed to push image: %w", err)
	}

	return nil
}

func (c *Client) PushImageWithProgress(tarPath, targetImage string) error {
	// Load image from tar
	img, err := crane.Load(tarPath, c.options...)
	if err != nil {
		return fmt.Errorf("failed to load image from tar: %w", err)
	}

	// Create remote options
	remoteOpts := []remote.Option{
		remote.WithAuthFromKeychain(authn.DefaultKeychain),
	}

	// Add insecure transport if needed
	for _, opt := range c.options {
		// Note: In production, you'd want to properly handle option extraction
		_ = opt
	}

	// Push to registry
	if err := crane.Push(img, targetImage, c.options...); err != nil {
		return fmt.Errorf("failed to push image: %w", err)
	}

	return nil
}
