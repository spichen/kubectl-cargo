package main

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
	"github.com/yourusername/kubectl-cargo/pkg/bundle"
)

func newPackCmd() *cobra.Command {
	var output string

	cmd := &cobra.Command{
		Use:   "pack [helm-chart-path]",
		Short: "Package a Helm chart with images into a cargo bundle",
		Long: `Creates a portable cargo bundle containing a Helm chart and all referenced container images.
The bundle can be transferred to any environment and deployed using the 'deploy' command.

Note: This command does NOT require Kubernetes or kubectl to be configured.
It only needs Docker/Podman and access to pull container images.`,
		Example: `  # Pack a local Helm chart
  kubectl cargo pack ./myapp-chart -o myapp-cargo.tar.gz

  # Pack a packaged Helm chart
  kubectl cargo pack myapp-1.0.0.tgz -o myapp-cargo.tar.gz`,
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			chartPath := args[0]

			fmt.Printf("Packing cargo bundle from %s...\n", chartPath)

			bundler := bundle.NewBundler()
			if err := bundler.CreateBundle(chartPath, output); err != nil {
				return fmt.Errorf("failed to create cargo bundle: %w", err)
			}

			fmt.Printf("✓ Cargo bundle created successfully: %s\n", output)
			
			// Get bundle info
			info, err := os.Stat(output)
			if err == nil {
				fmt.Printf("  Size: %.2f MB\n", float64(info.Size())/(1024*1024))
			}

			return nil
		},
	}

	cmd.Flags().StringVarP(&output, "output", "o", "cargo-bundle.tar.gz", "Output bundle file path")

	return cmd
}
