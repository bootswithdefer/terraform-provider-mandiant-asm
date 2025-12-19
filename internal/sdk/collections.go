// Copyright (c) HashiCorp, Inc.
// SPDX-License-Identifier: MPL-2.0

package sdk

import (
	"context"
	"encoding/json"
)

// Collection represents a Mandiant ASM collection.
type Collection struct {
	ID            int64  `json:"id"`
	UUID          string `json:"uuid"`
	Name          string `json:"name"`
	PrintableName string `json:"printable_name"`
	Type          string `json:"type"`
	EntityCount   int64  `json:"entity_count"`
	CreatedAt     string `json:"created_at"`
	ProjectID     int64  `json:"project-id"`
	ProjectUUID   string `json:"project_uuid"`
	ProjectName   string `json:"project_name"`
}

// GetCollections retrieves collections for a specific project from the Mandiant ASM API.
func (c *Client) GetCollections(ctx context.Context, projectID string) ([]Collection, error) {
	headers := map[string]string{
		"PROJECT-ID": projectID,
	}

	resp, err := c.Get(ctx, "/user_collections", headers)
	if err != nil {
		return nil, err
	}

	var collections []Collection
	if err := json.Unmarshal(resp.Result, &collections); err != nil {
		return nil, err
	}

	return collections, nil
}
