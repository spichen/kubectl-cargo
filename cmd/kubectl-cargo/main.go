package main

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
)

var version = "1.0.0"

func main() {
	rootCmd := newRootCmd()
	if err := rootCmd.Execute(); err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}
}

func newRootCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "kubectl-cargo",
		Short: "Package and deploy Kubernetes applications anywhere",
		Long: `kubectl-cargo is a kubectl plugin for packaging and deploying Kubernetes applications.
It creates portable bundles from Helm charts with container images, enabling deployment
to any environment with custom registry configurations.`,
		Version: version,
	}

	cmd.AddCommand(newPackCmd())
	cmd.AddCommand(newDeployCmd())
	cmd.AddCommand(newVersionCmd())

	return cmd
}

func newVersionCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "version",
		Short: "Print version information",
		Run: func(cmd *cobra.Command, args []string) {
			fmt.Printf("kubectl-cargo version %s\n", version)
		},
	}
}
