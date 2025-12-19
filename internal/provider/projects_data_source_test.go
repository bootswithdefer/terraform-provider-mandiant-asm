// Copyright (c) HashiCorp, Inc.
// SPDX-License-Identifier: MPL-2.0

package provider

import (
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

func TestAccProjectsDataSource(t *testing.T) {
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			// Read testing
			{
				Config: testAccProjectsDataSourceConfig,
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("data.mandiant-asm_projects.test", "id", "projects"),
					resource.TestCheckResourceAttrSet("data.mandiant-asm_projects.test", "projects.#"),
					resource.TestCheckResourceAttrSet("data.mandiant-asm_projects.test", "projects.0.id"),
					resource.TestCheckResourceAttrSet("data.mandiant-asm_projects.test", "projects.0.uuid"),
					resource.TestCheckResourceAttrSet("data.mandiant-asm_projects.test", "projects.0.name"),
					resource.TestCheckResourceAttrSet("data.mandiant-asm_projects.test", "projects.0.organization_name"),
					resource.TestCheckResourceAttrSet("data.mandiant-asm_projects.test", "projects.0.created_at"),
				),
			},
		},
	})
}

const testAccProjectsDataSourceConfig = `
data "mandiant-asm_projects" "test" {}
`
