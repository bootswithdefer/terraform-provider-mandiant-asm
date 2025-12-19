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
