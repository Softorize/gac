package cmd

import (
	"encoding/json"
	"fmt"
	"os"

	"github.com/Softorize/gac/internal/ga"
)

// ReportCmd groups report subcommands.
type ReportCmd struct {
	Run   ReportRunCmd   `cmd:"" help:"Run a GA4 report."`
	Batch ReportBatchCmd `cmd:"" help:"Run batch reports from JSON file."`
	Pivot ReportPivotCmd `cmd:"" help:"Run a pivot report."`
}

// ReportRunCmd runs a single GA4 report.
type ReportRunCmd struct {
	Dimensions []string `help:"Dimensions (comma-separated)." short:"d" sep:","`
	Metrics    []string `help:"Metrics (comma-separated)." short:"m" sep:","`
	StartDate  string   `help:"Start date (YYYY-MM-DD or relative: today, yesterday, 7daysAgo)." default:"28daysAgo" name:"start"`
	EndDate    string   `help:"End date." default:"yesterday" name:"end"`
	Filter     string   `help:"Filter expression (e.g., 'country==US')." name:"filter"`
	OrderBy    string   `help:"Order by field (prefix with - for desc, e.g., '-sessions')." name:"order-by"`
	Limit      int64    `help:"Maximum rows to return." default:"10000" name:"limit"`
}

// Run executes the report.
func (c *ReportRunCmd) Run(ctx *Context) error {
	propertyID, err := ctx.ResolveProperty()
	if err != nil {
		return err
	}

	startDate, err := ga.ParseDate(c.StartDate)
	if err != nil {
		return fmt.Errorf("invalid start date: %w", err)
	}
	endDate, err := ga.ParseDate(c.EndDate)
	if err != nil {
		return fmt.Errorf("invalid end date: %w", err)
	}

	filters, err := ga.ParseFilters(c.Filter)
	if err != nil {
		return fmt.Errorf("invalid filter: %w", err)
	}

	orderBys := parseOrderBy(c.OrderBy, c.Metrics)

	req := ga.ReportRequest{
		PropertyID: propertyID,
		Dimensions: c.Dimensions,
		Metrics:    c.Metrics,
		StartDate:  startDate,
		EndDate:    endDate,
		Filters:    filters,
		OrderBys:   orderBys,
		Limit:      c.Limit,
	}

	client, err := ctx.GAClient()
	if err != nil {
		return err
	}

	result, err := client.RunReport(ctx.ctx, &req)
	if err != nil {
		return err
	}
	return ctx.Formatter().FormatReport(os.Stdout, result)
}

// parseOrderBy parses an order-by string into OrderBy structs.
// A leading "-" indicates descending order.
func parseOrderBy(orderByStr string, metrics []string) []ga.OrderBy {
	if orderByStr == "" {
		return nil
	}

	desc := false
	field := orderByStr
	if len(field) > 0 && field[0] == '-' {
		desc = true
		field = field[1:]
	}

	isMetric := false
	for _, m := range metrics {
		if m == field {
			isMetric = true
			break
		}
	}

	return []ga.OrderBy{
		{
			FieldName: field,
			Desc:      desc,
			IsMetric:  isMetric,
		},
	}
}

// batchReportConfig represents a report configuration in a batch JSON file.
type batchReportConfig struct {
	Dimensions []string `json:"dimensions"`
	Metrics    []string `json:"metrics"`
	StartDate  string   `json:"start_date"`
	EndDate    string   `json:"end_date"`
	Filter     string   `json:"filter"`
	OrderBy    string   `json:"order_by"`
	Limit      int64    `json:"limit"`
}

// ReportBatchCmd runs batch reports from a JSON file.
type ReportBatchCmd struct {
	File string `arg:"" help:"Path to JSON file with report configurations."`
}

// Run executes batch reports.
func (c *ReportBatchCmd) Run(ctx *Context) error {
	propertyID, err := ctx.ResolveProperty()
	if err != nil {
		return err
	}

	data, err := os.ReadFile(c.File)
	if err != nil {
		return fmt.Errorf("reading batch file: %w", err)
	}

	var configs []batchReportConfig
	if err := json.Unmarshal(data, &configs); err != nil {
		return fmt.Errorf("parsing batch file: %w", err)
	}

	if len(configs) == 0 {
		return fmt.Errorf("batch file contains no report configurations")
	}

	requests := make([]*ga.ReportRequest, 0, len(configs))
	for i, cfg := range configs {
		startDate := cfg.StartDate
		if startDate == "" {
			startDate = "28daysAgo"
		}
		endDate := cfg.EndDate
		if endDate == "" {
			endDate = "yesterday"
		}

		start, err := ga.ParseDate(startDate)
		if err != nil {
			return fmt.Errorf("report %d: invalid start date: %w", i+1, err)
		}
		end, err := ga.ParseDate(endDate)
		if err != nil {
			return fmt.Errorf("report %d: invalid end date: %w", i+1, err)
		}

		filters, err := ga.ParseFilters(cfg.Filter)
		if err != nil {
			return fmt.Errorf("report %d: invalid filter: %w", i+1, err)
		}

		limit := cfg.Limit
		if limit == 0 {
			limit = 10000
		}

		orderBys := parseOrderBy(cfg.OrderBy, cfg.Metrics)

		requests = append(requests, &ga.ReportRequest{
			PropertyID: propertyID,
			Dimensions: cfg.Dimensions,
			Metrics:    cfg.Metrics,
			StartDate:  start,
			EndDate:    end,
			Filters:    filters,
			OrderBys:   orderBys,
			Limit:      limit,
		})
	}

	client, err := ctx.GAClient()
	if err != nil {
		return err
	}

	results, err := client.BatchRunReports(ctx.ctx, propertyID, requests)
	if err != nil {
		return err
	}

	for i, result := range results {
		if i > 0 {
			fmt.Fprintln(os.Stdout)
			fmt.Fprintf(os.Stdout, "--- Report %d ---\n", i+1)
		}
		if err := ctx.Formatter().FormatReport(os.Stdout, result); err != nil {
			return err
		}
	}
	return nil
}

// ReportPivotCmd runs a pivot report.
type ReportPivotCmd struct {
	Dimensions      []string `help:"Dimensions (comma-separated)." short:"d" sep:","`
	Metrics         []string `help:"Metrics (comma-separated)." short:"m" sep:","`
	PivotDimensions []string `help:"Pivot dimensions (comma-separated)." name:"pivot-on" sep:","`
	StartDate       string   `help:"Start date." default:"28daysAgo" name:"start"`
	EndDate         string   `help:"End date." default:"yesterday" name:"end"`
	Filter          string   `help:"Filter expression." name:"filter"`
	Limit           int64    `help:"Maximum rows." default:"10000" name:"limit"`
}

// Run executes a pivot report.
func (c *ReportPivotCmd) Run(ctx *Context) error {
	propertyID, err := ctx.ResolveProperty()
	if err != nil {
		return err
	}

	startDate, err := ga.ParseDate(c.StartDate)
	if err != nil {
		return fmt.Errorf("invalid start date: %w", err)
	}
	endDate, err := ga.ParseDate(c.EndDate)
	if err != nil {
		return fmt.Errorf("invalid end date: %w", err)
	}

	filters, err := ga.ParseFilters(c.Filter)
	if err != nil {
		return fmt.Errorf("invalid filter: %w", err)
	}

	req := ga.PivotRequest{
		ReportRequest: ga.ReportRequest{
			PropertyID: propertyID,
			Dimensions: c.Dimensions,
			Metrics:    c.Metrics,
			StartDate:  startDate,
			EndDate:    endDate,
			Filters:    filters,
			Limit:      c.Limit,
		},
		PivotDimensions: c.PivotDimensions,
		PivotMetrics:    c.Metrics,
	}

	client, err := ctx.GAClient()
	if err != nil {
		return err
	}

	result, err := client.RunPivotReport(ctx.ctx, &req)
	if err != nil {
		return err
	}
	return ctx.Formatter().FormatReport(os.Stdout, result)
}
