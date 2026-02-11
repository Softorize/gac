package cmd

import (
	"fmt"
	"os"

	"github.com/Softorize/gac/internal/ga"
)

// AudiencesCmd groups audience management subcommands.
type AudiencesCmd struct {
	List AudiencesListCmd `cmd:"" help:"List audiences."`
	Get  AudiencesGetCmd  `cmd:"" help:"Get audience details."`
}

// AudiencesListCmd lists audiences for a property.
type AudiencesListCmd struct{}

// Run lists audiences.
func (c *AudiencesListCmd) Run(ctx *Context) error {
	propertyID, err := ctx.ResolveProperty()
	if err != nil {
		return err
	}

	client, err := ctx.GAClient()
	if err != nil {
		return err
	}

	audiences, err := client.ListAudiences(ctx.ctx, propertyID)
	if err != nil {
		return err
	}
	return ctx.Formatter().FormatAudiences(os.Stdout, audiences)
}

// AudiencesGetCmd retrieves details for a specific audience.
type AudiencesGetCmd struct {
	AudienceID string `arg:"" help:"Audience display name or resource name."`
}

// Run retrieves and displays a single audience by filtering from the full list.
func (c *AudiencesGetCmd) Run(ctx *Context) error {
	propertyID, err := ctx.ResolveProperty()
	if err != nil {
		return err
	}

	client, err := ctx.GAClient()
	if err != nil {
		return err
	}

	audiences, err := client.ListAudiences(ctx.ctx, propertyID)
	if err != nil {
		return err
	}

	for _, a := range audiences {
		if a.Name == c.AudienceID || a.DisplayName == c.AudienceID {
			return ctx.Formatter().FormatAudiences(os.Stdout, []ga.Audience{a})
		}
	}

	return fmt.Errorf("audience %q not found", c.AudienceID)
}
