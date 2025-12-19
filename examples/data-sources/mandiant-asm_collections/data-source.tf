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

data "mandiant-asm_collections" "all" {
  for_each   = { for project in data.mandiant-asm_projects.all.projects : project.id => project }
  project_id = tostring(each.value.id)
}

output "projects" {
  value = data.mandiant-asm_projects.all.projects
}

output "collections_by_project" {
  value = {
    for project_id, collections in data.mandiant-asm_collections.all : project_id => {
      project_name = [for p in data.mandiant-asm_projects.all.projects : p.name if tostring(p.id) == project_id][0]
      collections  = collections.collections
    }
  }
}
