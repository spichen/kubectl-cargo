package main

import (
	"fmt"

	"github.com/spf13/cobra"
	"github.com/yourusername/kubectl-cargo/pkg/install"
)

func newDeployCmd() *cobra.Command {
	var (
		registry        string
		namespace       string
		releaseName     string
		insecure        bool
		valuesFiles     []string
		setValues       []string
		setStringValues []string
		setFileValues   []string
		setJSONValues   []string
		createNamespace bool
	)

	cmd := &cobra.Command{
		Use:   "deploy [cargo-bundle-file]",
		Short: "Deploy a cargo bundle to Kubernetes",
		Long: `Deploys an application from a cargo bundle by:
1. Extracting the bundle
2. Pushing container images to the specified registry
3. Installing the Helm chart with updated image references

Note: This command REQUIRES Kubernetes and kubectl to be configured.`,
		Example: `  # Deploy with Harbor registry
  kubectl cargo deploy myapp-cargo.tar.gz \
    --registry harbor.company.com/myproject \
    --release-name myapp \
    --namespace production

  # Deploy with custom values
  kubectl cargo deploy myapp-cargo.tar.gz \
    --registry harbor.company.com/myproject \
    --release-name myapp \
    --namespace production \
    --values prod-values.yaml \
    --set replicas=3

  # Deploy with authentication via environment variables
  export REGISTRY_USERNAME=admin
  export REGISTRY_PASSWORD=Harbor12345
  kubectl cargo deploy myapp-cargo.tar.gz \
    --registry harbor.company.com/myproject \
    --release-name myapp`,
		Args: cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			bundlePath := args[0]

			if registry == "" {
				return fmt.Errorf("--registry is required")
			}
			if releaseName == "" {
				return fmt.Errorf("--release-name is required")
			}

			fmt.Printf("Deploying from cargo bundle: %s\n", bundlePath)
			fmt.Printf("Target registry: %s\n", registry)
			fmt.Printf("Namespace: %s\n", namespace)
			fmt.Printf("Release name: %s\n", releaseName)
			fmt.Println()

			opts := &install.Options{
				BundlePath:      bundlePath,
				Registry:        registry,
				Namespace:       namespace,
				ReleaseName:     releaseName,
				Insecure:        insecure,
				ValuesFiles:     valuesFiles,
				SetValues:       setValues,
				SetStringValues: setStringValues,
				SetFileValues:   setFileValues,
				SetJSONValues:   setJSONValues,
				CreateNamespace: createNamespace,
			}

			installer := install.NewInstaller()
			if err := installer.Install(opts); err != nil {
				return fmt.Errorf("deployment failed: %w", err)
			}

			fmt.Println("\n✓ Deployment completed successfully!")
			fmt.Printf("  Release: %s\n", releaseName)
			fmt.Printf("  Namespace: %s\n", namespace)

			return nil
		},
	}

	// Required flags
	cmd.Flags().StringVar(&registry, "registry", "", "Target registry (e.g., harbor.company.com/myproject) [required]")
	cmd.Flags().StringVar(&releaseName, "release-name", "", "Helm release name [required]")
	cmd.MarkFlagRequired("registry")
	cmd.MarkFlagRequired("release-name")

	// Optional flags
	cmd.Flags().StringVarP(&namespace, "namespace", "n", "default", "Kubernetes namespace")
	cmd.Flags().BoolVar(&insecure, "insecure", false, "Allow insecure registry connections")
	cmd.Flags().BoolVar(&createNamespace, "create-namespace", false, "Create namespace if it doesn't exist")

	// Helm value override flags
	cmd.Flags().StringArrayVarP(&valuesFiles, "values", "f", []string{}, "Specify values in a YAML file (can specify multiple)")
	cmd.Flags().StringArrayVar(&setValues, "set", []string{}, "Set values on the command line (can specify multiple, format: key=value)")
	cmd.Flags().StringArrayVar(&setStringValues, "set-string", []string{}, "Set STRING values on the command line (format: key=value)")
	cmd.Flags().StringArrayVar(&setFileValues, "set-file", []string{}, "Set values from files (format: key=filepath)")
	cmd.Flags().StringArrayVar(&setJSONValues, "set-json", []string{}, "Set JSON values on the command line (format: key=jsonval)")

	return cmd
}
