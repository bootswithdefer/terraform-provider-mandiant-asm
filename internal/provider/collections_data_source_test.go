// Copyright (c) HashiCorp, Inc.
// SPDX-License-Identifier: MPL-2.0

package provider

import (
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

func TestAccCollectionsDataSource(t *testing.T) {
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			// Read testing
			{
				Config: testAccCollectionsDataSourceConfig,
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("data.mandiant-asm_collections.test", "id", "collections"),
					resource.TestCheckResourceAttrSet("data.mandiant-asm_collections.test", "collections.#"),
				),
			},
		},
	})
}

const testAccCollectionsDataSourceConfig = `
data "mandiant-asm_collections" "test" {
  project_id = "27177"
}
`
