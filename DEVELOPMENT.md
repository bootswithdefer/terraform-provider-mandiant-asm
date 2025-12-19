# Terraform Provider Development Instructions

## Prerequisites
- Go 1.24+
- Terraform CLI (for documentation generation)
- golangci-lint (for linting)

## Development Workflow

### 1. Code Formatting & Linting
```bash
# Format Go code
make fmt

# Run linting
make lint
```

### 2. Build & Install Provider
```bash
# Build the provider
make build

# Install the provider locally
make install

# Or run the default target (fmt + lint + install + generate)
make
```

### 3. Generate Documentation
```bash
# Generate docs, format examples, and apply copyright headers
make generate
```

### 4. Testing
```bash
# Run unit tests
make test

# Run acceptance tests (requires API credentials)
make testacc
```

### 5. Key Files to Update When Adding Features

#### New Data Sources:
1. Create `internal/provider/{name}_data_source.go`
2. Add to `DataSources()` in `internal/provider/provider.go`
3. Create example in `examples/data-sources/{name}/`
4. Run `make generate` to create docs

#### New Resources:
1. Create `internal/provider/{name}_resource.go`
2. Add to `Resources()` in `internal/provider/provider.go`
3. Create example in `examples/resources/{name}/`
4. Run `make generate` to create docs

#### Provider Configuration:
- Update `MandiantASMProviderModel` in `internal/provider/provider.go`
- Update schema in `Schema()` method
- Update `Configure()` method to handle new config

### 6. Common Commands
```bash
# Full development cycle (default target)
make

# Quick build check
make build

# Format and lint only
make fmt lint

# Test everything
make test testacc
```

### 7. Available Make Targets
- `make` - Default: fmt + lint + install + generate
- `make build` - Build the provider
- `make install` - Build and install locally
- `make fmt` - Format Go code
- `make lint` - Run golangci-lint
- `make generate` - Generate documentation
- `make test` - Run unit tests
- `make testacc` - Run acceptance tests
