package cmd

import (
	"os"
	"strings"
)

// MetadataCmd lists available GA4 dimensions and metrics.
type MetadataCmd struct {
	Type   string `help:"Filter by type: dimensions, metrics, all." default:"all" enum:"dimensions,metrics,all" name:"type"`
	Search string `help:"Search pattern to filter results." name:"search"`
}

// Run lists metadata (dimensions and metrics).
func (c *MetadataCmd) Run(ctx *Context) error {
	propertyID, err := ctx.ResolveProperty()
	if err != nil {
		return err
	}

	client, err := ctx.GAClient()
	if err != nil {
		return err
	}

	items, err := client.GetMetadata(ctx.ctx, propertyID)
	if err != nil {
		return err
	}

	// Filter by type.
	if c.Type != "all" {
		filtered := items[:0]
		for _, item := range items {
			switch c.Type {
			case "dimensions":
				if item.Type == "DIMENSION" {
					filtered = append(filtered, item)
				}
			case "metrics":
				if item.Type == "METRIC" {
					filtered = append(filtered, item)
				}
			}
		}
		items = filtered
	}

	// Filter by search pattern.
	if c.Search != "" {
		search := strings.ToLower(c.Search)
		filtered := items[:0]
		for _, item := range items {
			if strings.Contains(strings.ToLower(item.APIName), search) ||
				strings.Contains(strings.ToLower(item.UIName), search) ||
				strings.Contains(strings.ToLower(item.Description), search) ||
				strings.Contains(strings.ToLower(item.Category), search) {
				filtered = append(filtered, item)
			}
		}
		items = filtered
	}

	return ctx.Formatter().FormatMetadata(os.Stdout, items)
}
