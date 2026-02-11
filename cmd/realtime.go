package cmd

import (
	"fmt"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/Softorize/gac/internal/ga"
)

// RealtimeCmd queries realtime GA4 data.
type RealtimeCmd struct {
	Dimensions []string `help:"Dimensions." short:"d" sep:","`
	Metrics    []string `help:"Metrics." short:"m" sep:","`
	Filter     string   `help:"Filter expression."`
	Watch      bool     `help:"Continuously refresh data." default:"false"`
	Interval   int      `help:"Refresh interval in seconds (with --watch)." default:"30"`
}

// Run executes a realtime report, optionally in watch mode.
func (c *RealtimeCmd) Run(ctx *Context) error {
	propertyID, err := ctx.ResolveProperty()
	if err != nil {
		return err
	}

	filters, err := ga.ParseFilters(c.Filter)
	if err != nil {
		return fmt.Errorf("invalid filter: %w", err)
	}

	client, err := ctx.GAClient()
	if err != nil {
		return err
	}

	req := &ga.ReportRequest{
		PropertyID: propertyID,
		Dimensions: c.Dimensions,
		Metrics:    c.Metrics,
		Filters:    filters,
	}

	if !c.Watch {
		result, err := client.RunRealtimeReport(ctx.ctx, req)
		if err != nil {
			return err
		}
		return ctx.Formatter().FormatReport(os.Stdout, result)
	}

	// Watch mode: loop with signal handling.
	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM)
	defer signal.Stop(sigCh)

	interval := time.Duration(c.Interval) * time.Second
	if interval < time.Second {
		interval = time.Second
	}

	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	// Run immediately on start.
	if err := c.runOnce(ctx, client, req); err != nil {
		return err
	}

	for {
		select {
		case <-sigCh:
			fmt.Fprintln(os.Stderr, "\nStopped.")
			return nil
		case <-ticker.C:
			if err := c.runOnce(ctx, client, req); err != nil {
				fmt.Fprintf(os.Stderr, "Error: %v\n", err)
			}
		}
	}
}

func (c *RealtimeCmd) runOnce(ctx *Context, client *ga.Client, req *ga.ReportRequest) error {
	// Clear screen.
	fmt.Print("\033[H\033[2J")
	fmt.Fprintf(os.Stderr, "Realtime data (refreshing every %ds, Ctrl+C to stop)\n\n", c.Interval)

	result, err := client.RunRealtimeReport(ctx.ctx, req)
	if err != nil {
		return err
	}
	return ctx.Formatter().FormatReport(os.Stdout, result)
}
