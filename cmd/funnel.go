package cmd

import (
	"encoding/json"
	"fmt"
	"os"

	"github.com/Softorize/gac/internal/ga"
)

// FunnelCmd runs funnel analysis.
type FunnelCmd struct {
	Steps     string `help:"Funnel steps as JSON array." name:"steps"`
	StepsFile string `help:"Path to JSON file with funnel steps." name:"steps-file"`
	StartDate string `help:"Start date." default:"28daysAgo" name:"start"`
	EndDate   string `help:"End date." default:"yesterday" name:"end"`
}

// Run executes the funnel analysis.
func (c *FunnelCmd) Run(ctx *Context) error {
	propertyID, err := ctx.ResolveProperty()
	if err != nil {
		return err
	}

	steps, err := c.parseSteps()
	if err != nil {
		return err
	}

	if len(steps) < 2 {
		return fmt.Errorf("funnel requires at least 2 steps")
	}

	startDate, err := ga.ParseDate(c.StartDate)
	if err != nil {
		return fmt.Errorf("invalid start date: %w", err)
	}
	endDate, err := ga.ParseDate(c.EndDate)
	if err != nil {
		return fmt.Errorf("invalid end date: %w", err)
	}

	req := ga.FunnelRequest{
		PropertyID: propertyID,
		Steps:      steps,
		StartDate:  startDate,
		EndDate:    endDate,
	}

	client, err := ctx.GAClient()
	if err != nil {
		return err
	}

	result, err := client.RunFunnelReport(ctx.ctx, &req)
	if err != nil {
		return err
	}
	return ctx.Formatter().FormatFunnel(os.Stdout, result)
}

func (c *FunnelCmd) parseSteps() ([]ga.FunnelStep, error) {
	var data []byte
	var err error

	switch {
	case c.Steps != "" && c.StepsFile != "":
		return nil, fmt.Errorf("specify either --steps or --steps-file, not both")
	case c.Steps != "":
		data = []byte(c.Steps)
	case c.StepsFile != "":
		data, err = os.ReadFile(c.StepsFile)
		if err != nil {
			return nil, fmt.Errorf("reading steps file: %w", err)
		}
	default:
		return nil, fmt.Errorf("funnel steps required: use --steps or --steps-file")
	}

	var steps []ga.FunnelStep
	if err := json.Unmarshal(data, &steps); err != nil {
		return nil, fmt.Errorf("parsing funnel steps JSON: %w", err)
	}
	return steps, nil
}
