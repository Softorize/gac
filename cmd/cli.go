package cmd

import (
	"context"
	"fmt"

	"github.com/Softorize/gac/internal/auth"
	"github.com/Softorize/gac/internal/config"
	"github.com/Softorize/gac/internal/ga"
	"github.com/Softorize/gac/internal/output"
)

// CLI is the root command structure for gac.
type CLI struct {
	// Global flags
	Account  string `help:"GA4 account ID." env:"GAC_ACCOUNT" short:"a"`
	Property string `help:"GA4 property ID." env:"GAC_PROPERTY" short:"p"`
	JSON     bool   `help:"Output as JSON." env:"GAC_JSON"`
	Plain    bool   `help:"Output as plain TSV (no colors/borders)." env:"GAC_PLAIN"`
	Color    string `help:"Color mode: auto, always, never." default:"auto" enum:"auto,always,never"`
	Verbose  bool   `help:"Enable verbose output." short:"v"`
	NoInput  bool   `help:"Disable interactive prompts."`
	Force    bool   `help:"Skip confirmation prompts." short:"f"`

	// Subcommands
	Auth       AuthCmd       `cmd:"" help:"Manage authentication."`
	Accounts   AccountsCmd   `cmd:"" help:"Manage GA4 accounts."`
	Properties PropertiesCmd `cmd:"" help:"Manage GA4 properties."`
	Streams    StreamsCmd    `cmd:"" help:"Manage data streams."`
	Report     ReportCmd     `cmd:"" help:"Run GA4 reports."`
	Realtime   RealtimeCmd   `cmd:"" help:"Query realtime data."`
	Funnel     FunnelCmd     `cmd:"" help:"Run funnel analysis."`
	Metadata   MetadataCmd   `cmd:"" help:"List available dimensions and metrics."`
	Audiences  AudiencesCmd  `cmd:"" help:"Manage audiences."`
	Custom     CustomCmd     `cmd:"" help:"Manage custom dimensions and metrics."`
	Config     ConfigCmd     `cmd:"" help:"Manage configuration."`
	Version    VersionCmd    `cmd:"" help:"Print version information."`
	Completion CompletionCmd `cmd:"" help:"Generate shell completions."`
}

// Context holds shared state for all commands.
type Context struct {
	Config     *config.Config
	JSON       bool
	Plain      bool
	Verbose    bool
	Color      bool
	AccountID  string
	PropertyID string

	ctx       context.Context
	client    *ga.Client
	formatter output.Formatter
}

// GAClient returns the GA4 API client, creating it lazily.
func (c *Context) GAClient() (*ga.Client, error) {
	if c.client != nil {
		return c.client, nil
	}
	ts, err := auth.GetTokenSource(c.ctx)
	if err != nil {
		return nil, fmt.Errorf("not authenticated: %w\nRun 'gac auth login' to authenticate", err)
	}
	client, err := ga.NewClient(c.ctx, ts)
	if err != nil {
		return nil, err
	}
	c.client = client
	return c.client, nil
}

// Formatter returns the output formatter.
func (c *Context) Formatter() output.Formatter {
	if c.formatter != nil {
		return c.formatter
	}
	format := "table"
	if c.JSON {
		format = "json"
	} else if c.Plain {
		format = "plain"
	}
	c.formatter = output.NewFormatter(format, c.Color)
	return c.formatter
}

// ResolveProperty resolves the property ID from flag, config, or error.
func (c *Context) ResolveProperty() (string, error) {
	if c.PropertyID != "" {
		return c.PropertyID, nil
	}
	if c.Config != nil && c.Config.DefaultProperty != "" {
		return c.Config.DefaultProperty, nil
	}
	return "", fmt.Errorf("property ID required: use --property/-p flag or set default with 'gac config set default_property <ID>'")
}

// ResolveAccount resolves the account ID from flag, config, or error.
func (c *Context) ResolveAccount() (string, error) {
	if c.AccountID != "" {
		return c.AccountID, nil
	}
	if c.Config != nil && c.Config.DefaultAccount != "" {
		return c.Config.DefaultAccount, nil
	}
	return "", fmt.Errorf("account ID required: use --account/-a flag or set default with 'gac config set default_account <ID>'")
}

// NewContext creates a new command context.
func NewContext(cli *CLI, cfg *config.Config) *Context {
	colorEnabled := output.ShouldColorize(output.ParseColorMode(cli.Color))
	return &Context{
		Config:     cfg,
		JSON:       cli.JSON,
		Plain:      cli.Plain,
		Verbose:    cli.Verbose,
		Color:      colorEnabled,
		AccountID:  cli.Account,
		PropertyID: cli.Property,
		ctx:        context.Background(),
	}
}
