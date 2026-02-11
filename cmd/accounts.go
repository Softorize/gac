package cmd

import "os"

// AccountsCmd groups account management subcommands.
type AccountsCmd struct {
	List AccountsListCmd `cmd:"" help:"List all accessible accounts."`
	Get  AccountsGetCmd  `cmd:"" help:"Get account details."`
}

// AccountsListCmd lists all GA4 accounts.
type AccountsListCmd struct{}

// Run lists all accessible accounts.
func (c *AccountsListCmd) Run(ctx *Context) error {
	client, err := ctx.GAClient()
	if err != nil {
		return err
	}
	accounts, err := client.ListAccounts(ctx.ctx)
	if err != nil {
		return err
	}
	return ctx.Formatter().FormatAccounts(os.Stdout, accounts)
}

// AccountsGetCmd retrieves details for a specific account.
type AccountsGetCmd struct {
	ID string `arg:"" help:"Account ID."`
}

// Run retrieves and displays a single account.
func (c *AccountsGetCmd) Run(ctx *Context) error {
	client, err := ctx.GAClient()
	if err != nil {
		return err
	}
	account, err := client.GetAccount(ctx.ctx, c.ID)
	if err != nil {
		return err
	}
	return ctx.Formatter().FormatAccount(os.Stdout, account)
}
