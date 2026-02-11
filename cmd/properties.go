package cmd

import (
	"fmt"
	"os"
)

// PropertiesCmd groups property management subcommands.
type PropertiesCmd struct {
	List PropertiesListCmd `cmd:"" help:"List properties."`
	Get  PropertiesGetCmd  `cmd:"" help:"Get property details."`
}

// PropertiesListCmd lists GA4 properties.
type PropertiesListCmd struct {
	Account string `help:"Filter by account ID." name:"account-id"`
}

// Run lists properties, optionally filtered by account.
func (c *PropertiesListCmd) Run(ctx *Context) error {
	client, err := ctx.GAClient()
	if err != nil {
		return err
	}

	accountID := c.Account
	if accountID == "" {
		accountID = ctx.AccountID
		if accountID == "" && ctx.Config != nil {
			accountID = ctx.Config.DefaultAccount
		}
	}
	if accountID == "" {
		return fmt.Errorf("account ID required: use --account/-a flag or set default with 'gac config set default_account <ID>'")
	}

	properties, err := client.ListProperties(ctx.ctx, accountID)
	if err != nil {
		return err
	}
	return ctx.Formatter().FormatProperties(os.Stdout, properties)
}

// PropertiesGetCmd retrieves details for a specific property.
type PropertiesGetCmd struct {
	ID string `arg:"" help:"Property ID."`
}

// Run retrieves and displays a single property.
func (c *PropertiesGetCmd) Run(ctx *Context) error {
	client, err := ctx.GAClient()
	if err != nil {
		return err
	}
	property, err := client.GetProperty(ctx.ctx, c.ID)
	if err != nil {
		return err
	}
	return ctx.Formatter().FormatProperty(os.Stdout, property)
}
