# Terraform Provider for Mandiant Attack Surface Management (ASM)

This provider allows you to interact with Mandiant ASM resources through Terraform.

## Requirements

- [Terraform](https://developer.hashicorp.com/terraform/downloads) >= 1.0 or [OpenTofu](https://opentofu.org/docs/intro/install/) >= 1.6
- [Go](https://golang.org/doc/install) >= 1.24

## Building The Provider

1. Clone the repository
1. Enter the repository directory
1. Build the provider using the Go `install` command:

```shell
go install
```

## Using the provider

```terraform
terraform {
  required_providers {
    mandiant-asm = {
      source = "enterprise-technology/mandiant-asm"
    }
  }
}

provider "mandiant-asm" {
  # API key will be read from MANDIANT_ASM_API_KEY environment variable
}

data "mandiant-asm_projects" "all" {}

output "projects" {
  value = data.mandiant-asm_projects.all.projects
}
```

**Note**: When running examples, use `tofu` instead of `terraform` commands (e.g., `tofu init`, `tofu plan`, `tofu apply`). Always run `make install` first to build the latest provider binary.

**Important**: Never modify files outside of the repository directory.

## Developing the Provider

If you wish to work on the provider, you'll first need [Go](http://www.golang.org) installed on your machine (see [Requirements](#requirements) above).

To compile the provider, run `go install`. This will build the provider and put the provider binary in the `$GOPATH/bin` directory.

To generate or update documentation, run `make generate`.

**Important**: After making any Go code changes, always run linting and formatting:

```shell
make lint
make fmt
```

In order to run the full suite of Acceptance tests, run `make testacc`.

*Note:* Acceptance tests create real resources, and often cost money to run.

```shell
make testacc
```

## Adding New Functionality

**CRITICAL**: Always check the OpenAPI specification (`asm-attack-surface-management.json`) before adding new functionality. This file contains the authoritative API documentation including:

- Correct API endpoints and paths
- Required authentication headers
- Request/response schemas
- Parameter requirements

The OpenAPI spec is the source of truth for API implementation details.
