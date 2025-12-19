// Copyright (c) HashiCorp, Inc.
// SPDX-License-Identifier: MPL-2.0

package sdk

import (
	"context"
	"encoding/json"
)

// Project represents a Mandiant ASM project.
type Project struct {
	ID               int64  `json:"id"`
	UUID             string `json:"uuid"`
	Name             string `json:"name"`
	OwnerEmail       string `json:"owner_email"`
	OrganizationName string `json:"organization_name"`
	OrganizationUUID string `json:"organization_uuid"`
	CreatedAt        string `json:"created_at"`
	Role             string `json:"role"`
	Primary          bool   `json:"primary"`
	Deleted          bool   `json:"deleted"`
	PlanStatus       string `json:"plan_status"`
	Description      string `json:"description"`
	Icon             string `json:"icon"`
}

// GetProjects retrieves all projects from the Mandiant ASM API.
func (c *Client) GetProjects(ctx context.Context) ([]Project, error) {
	resp, err := c.Get(ctx, "/projects", nil)
	if err != nil {
		return nil, err
	}

	var projects []Project
	if err := json.Unmarshal(resp.Result, &projects); err != nil {
		return nil, err
	}

	return projects, nil
}
