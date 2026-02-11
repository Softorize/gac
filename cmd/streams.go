package cmd

import "os"

// StreamsCmd groups data stream management subcommands.
type StreamsCmd struct {
	List StreamsListCmd `cmd:"" help:"List data streams for a property."`
	Get  StreamsGetCmd  `cmd:"" help:"Get data stream details."`
}

// StreamsListCmd lists data streams for a property.
type StreamsListCmd struct{}

// Run lists data streams.
func (c *StreamsListCmd) Run(ctx *Context) error {
	propertyID, err := ctx.ResolveProperty()
	if err != nil {
		return err
	}

	client, err := ctx.GAClient()
	if err != nil {
		return err
	}
	streams, err := client.ListDataStreams(ctx.ctx, propertyID)
	if err != nil {
		return err
	}
	return ctx.Formatter().FormatDataStreams(os.Stdout, streams)
}

// StreamsGetCmd retrieves details for a specific data stream.
type StreamsGetCmd struct {
	StreamID string `arg:"" help:"Data stream ID."`
}

// Run retrieves and displays a single data stream.
func (c *StreamsGetCmd) Run(ctx *Context) error {
	propertyID, err := ctx.ResolveProperty()
	if err != nil {
		return err
	}

	client, err := ctx.GAClient()
	if err != nil {
		return err
	}
	stream, err := client.GetDataStream(ctx.ctx, propertyID, c.StreamID)
	if err != nil {
		return err
	}
	return ctx.Formatter().FormatDataStream(os.Stdout, stream)
}
