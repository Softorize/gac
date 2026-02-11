package cmd

import "os"

// CustomCmd groups custom dimensions and metrics subcommands.
type CustomCmd struct {
	Dimensions CustomDimensionsCmd `cmd:"" help:"Manage custom dimensions."`
	Metrics    CustomMetricsCmd    `cmd:"" help:"Manage custom metrics."`
}

// CustomDimensionsCmd groups custom dimension subcommands.
type CustomDimensionsCmd struct {
	List CustomDimensionsListCmd `cmd:"" help:"List custom dimensions."`
}

// CustomDimensionsListCmd lists custom dimensions for a property.
type CustomDimensionsListCmd struct{}

// Run lists custom dimensions.
func (c *CustomDimensionsListCmd) Run(ctx *Context) error {
	propertyID, err := ctx.ResolveProperty()
	if err != nil {
		return err
	}

	client, err := ctx.GAClient()
	if err != nil {
		return err
	}

	dims, err := client.ListCustomDimensions(ctx.ctx, propertyID)
	if err != nil {
		return err
	}
	return ctx.Formatter().FormatCustomDimensions(os.Stdout, dims)
}

// CustomMetricsCmd groups custom metric subcommands.
type CustomMetricsCmd struct {
	List CustomMetricsListCmd `cmd:"" help:"List custom metrics."`
}

// CustomMetricsListCmd lists custom metrics for a property.
type CustomMetricsListCmd struct{}

// Run lists custom metrics.
func (c *CustomMetricsListCmd) Run(ctx *Context) error {
	propertyID, err := ctx.ResolveProperty()
	if err != nil {
		return err
	}

	client, err := ctx.GAClient()
	if err != nil {
		return err
	}

	metrics, err := client.ListCustomMetrics(ctx.ctx, propertyID)
	if err != nil {
		return err
	}
	return ctx.Formatter().FormatCustomMetrics(os.Stdout, metrics)
}
