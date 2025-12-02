# Quick Start Guide

This guide will help you get started with kubectl-cargo in 5 minutes.

## Prerequisites

- Go 1.21+ installed
- kubectl configured
- Docker or Podman running
- Access to a Kubernetes cluster

## Step 1: Build the Tool

```bash
# Clone and build
git clone https://github.com/yourusername/kubectl-cargo.git
cd kubectl-cargo
make build

# Install to PATH
sudo make install

# Verify
kubectl cargo version
```

## Step 2: Create a Test Bundle

We've included a sample Helm chart in the `examples` directory:

```bash
# Create a pack from the sample chart
kubectl cargo pack ./examples/sample-chart -o test-bundle.tar.gz

# This will:
# - Load the Helm chart
# - Pull nginx:1.21 and postgres:14 images
# - Package everything into test-bundle.tar.gz
```

Expected output:
```
Creating cargo pack from ./examples/sample-chart...
Loading Helm chart...
Found 2 container images
Copying Helm chart...
Pulling container images...
  [1/2] Pulling nginx:1.21...
  [2/2] Pulling postgres:14...
Creating pack metadata...
Creating pack archive...
✓ Bundle created successfully: test-bundle.tar.gz
  Size: 245.67 MB
```

## Step 3: Set Up a Local Registry (Optional)

For testing, you can run a local Docker registry:

```bash
# Start a local registry
docker run -d -p 5000:5000 --name registry registry:2

# Verify it's running
curl http://localhost:5000/v2/_catalog
```

## Step 4: Install the Bundle

```bash
# Install to your cluster with local registry
kubectl cargo deploy test-bundle.tar.gz \
  --registry localhost:5000 \
  --release-name my-app \
  --namespace default

# This will:
# - Extract the bundle
# - Push images to localhost:5000
# - Install the Helm chart
```

Expected output:
```
Installing from bundle: test-bundle.tar.gz
Target registry: localhost:5000
Namespace: default
Release name: my-app

Extracting bundle...
Reading pack metadata...
Bundle: sample-app v1.0.0
Images to push: 2

Pushing images to target registry...
  [1/2] Pushing nginx:1.21...
      → localhost:5000/nginx:1.21
  [2/2] Pushing postgres:14...
      → localhost:5000/postgres:14

Installing Helm chart...
Release my-app installed in namespace default

✓ Installation completed successfully!
  Release: my-app
  Namespace: default
```

## Step 5: Verify the Installation

```bash
# Check the deployment
kubectl get pods -n default

# Check the Helm release
helm list -n default

# View the pod logs
kubectl logs -n default -l app=sample-app
```

## Step 6: Test with Custom Values

Create a custom values file:

```bash
cat > custom-values.yaml << EOF
replicaCount: 2
resources:
  requests:
    memory: 256Mi
    cpu: 100m
EOF
```

Install with custom values:

```bash
kubectl cargo deploy test-bundle.tar.gz \
  --registry localhost:5000 \
  --release-name my-app-custom \
  --namespace default \
  --values custom-values.yaml \
  --set image.tag=latest
```

## Step 7: Clean Up

```bash
# Uninstall the Helm release
helm uninstall my-app -n default
helm uninstall my-app-custom -n default

# Stop the local registry (if you started one)
docker stop registry
docker rm registry

# Remove the test bundle
rm test-bundle.tar.gz
```

## Next Steps

Now that you've completed the quick start, try:

1. **Create a pack from your own Helm chart**
   ```bash
   kubectl cargo pack /path/to/your/chart -o your-bundle.tar.gz
   ```

2. **Test with Harbor or another registry**
   ```bash
   # Login to Harbor
   docker login harbor.company.com
   
   # Install with Harbor
   kubectl cargo deploy your-bundle.tar.gz \
     --registry harbor.company.com/myproject \
     --release-name myapp \
     --namespace production
   ```

3. **Test airgap scenario**
   - Create pack on a machine with internet
   - Transfer pack to airgap machine (USB, secure transfer, etc.)
   - Install pack on airgap machine with local registry

4. **Explore advanced features**
   - Multiple values files
   - Complex value overrides
   - Different namespaces
   - RBAC configurations

## Troubleshooting

### "command not found: kubectl-cargo"

Make sure the binary is in your PATH:
```bash
echo $PATH
which kubectl-cargo
```

If not found, try:
```bash
sudo cp build/kubectl-cargo /usr/local/bin/
```

### "failed to pull image"

Ensure Docker/Podman is running:
```bash
docker ps
```

### "failed to push image"

Check registry connectivity:
```bash
curl http://localhost:5000/v2/_catalog
```

For authenticated registries, ensure you're logged in:
```bash
docker login harbor.company.com
# or
export REGISTRY_USERNAME=admin
export REGISTRY_PASSWORD=yourpass
```

### "connection refused" to registry

For insecure registries, use the `--insecure` flag:
```bash
kubectl cargo deploy bundle.tar.gz \
  --registry harbor.company.com/myproject \
  --release-name myapp \
  --insecure
```

## Need Help?

- Read the full [README.md](README.md)
- Check [GitHub Issues](https://github.com/yourusername/kubectl-cargo/issues)
- Review example charts in `examples/`

Happy bundling! 🚀
