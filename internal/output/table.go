package output

import (
	"fmt"
	"io"
	"strings"

	"github.com/Softorize/gac/internal/ga"
	"github.com/olekukonko/tablewriter"
)

// TableFormatter outputs data as formatted tables.
type TableFormatter struct {
	color bool
}

func (f *TableFormatter) newTable(w io.Writer, headers []string) *tablewriter.Table {
	table := tablewriter.NewWriter(w)
	if f.color {
		colored := make([]string, len(headers))
		for i, h := range headers {
			colored[i] = Colorize(h, BoldCyan, true)
		}
		table.SetHeader(colored)
	} else {
		table.SetHeader(headers)
	}
	table.SetBorder(false)
	table.SetAutoWrapText(false)
	table.SetAutoFormatHeaders(false)
	table.SetHeaderAlignment(tablewriter.ALIGN_LEFT)
	table.SetAlignment(tablewriter.ALIGN_LEFT)
	table.SetCenterSeparator("")
	table.SetColumnSeparator("  ")
	table.SetRowSeparator("")
	table.SetHeaderLine(false)
	table.SetTablePadding("  ")
	table.SetNoWhiteSpace(true)
	return table
}

func (f *TableFormatter) FormatAccounts(w io.Writer, accounts []ga.Account) error {
	table := f.newTable(w, []string{"ID", "Name", "Created"})
	for _, a := range accounts {
		table.Append([]string{a.ID, a.DisplayName, a.CreateTime})
	}
	table.Render()
	return nil
}

func (f *TableFormatter) FormatAccount(w io.Writer, account *ga.Account) error {
	return f.FormatKeyValue(w, map[string]string{
		"ID":      account.ID,
		"Name":    account.DisplayName,
		"Created": account.CreateTime,
		"Updated": account.UpdateTime,
	})
}

func (f *TableFormatter) FormatProperties(w io.Writer, properties []ga.Property) error {
	table := f.newTable(w, []string{"ID", "Name", "Account", "Time Zone", "Currency"})
	for _, p := range properties {
		table.Append([]string{p.ID, p.DisplayName, p.AccountID, p.TimeZone, p.CurrencyCode})
	}
	table.Render()
	return nil
}

func (f *TableFormatter) FormatProperty(w io.Writer, property *ga.Property) error {
	return f.FormatKeyValue(w, map[string]string{
		"ID":            property.ID,
		"Name":          property.DisplayName,
		"Account":       property.AccountID,
		"Time Zone":     property.TimeZone,
		"Currency":      property.CurrencyCode,
		"Industry":      property.IndustryCategory,
		"Service Level": property.ServiceLevel,
		"Created":       property.CreateTime,
		"Updated":       property.UpdateTime,
	})
}

func (f *TableFormatter) FormatDataStreams(w io.Writer, streams []ga.DataStream) error {
	table := f.newTable(w, []string{"ID", "Name", "Type", "Measurement ID", "URL"})
	for _, s := range streams {
		mid := ""
		uri := ""
		if s.WebStreamData != nil {
			mid = s.WebStreamData.MeasurementID
			uri = s.WebStreamData.DefaultURI
		}
		table.Append([]string{s.ID, s.DisplayName, s.Type, mid, uri})
	}
	table.Render()
	return nil
}

func (f *TableFormatter) FormatDataStream(w io.Writer, stream *ga.DataStream) error {
	data := map[string]string{
		"ID":      stream.ID,
		"Name":    stream.DisplayName,
		"Type":    stream.Type,
		"Created": stream.CreateTime,
		"Updated": stream.UpdateTime,
	}
	if stream.WebStreamData != nil {
		data["Measurement ID"] = stream.WebStreamData.MeasurementID
		data["Default URI"] = stream.WebStreamData.DefaultURI
	}
	return f.FormatKeyValue(w, data)
}

func (f *TableFormatter) FormatReport(w io.Writer, result *ga.ReportResult) error {
	headers := make([]string, len(result.Headers))
	alignments := make([]int, len(result.Headers))
	for i, h := range result.Headers {
		headers[i] = h.Name
		if h.Type == "METRIC" {
			alignments[i] = tablewriter.ALIGN_RIGHT
		} else {
			alignments[i] = tablewriter.ALIGN_LEFT
		}
	}

	table := f.newTable(w, headers)
	table.SetColumnAlignment(alignments)

	for _, row := range result.Rows {
		table.Append(row.Values)
	}
	table.Render()

	if result.Metadata != nil {
		fmt.Fprintf(w, "\n")
		if result.Metadata.SubjectToThresholding {
			msg := "Note: Results may be subject to thresholding."
			fmt.Fprintln(w, Colorize(msg, Yellow, f.color))
		}
	}
	fmt.Fprintf(w, "Total rows: %d\n", result.RowCount)
	return nil
}

func (f *TableFormatter) FormatFunnel(w io.Writer, result *ga.FunnelResult) error {
	table := f.newTable(w, []string{"Step", "Users", "Completion Rate"})
	for i, step := range result.Steps {
		rate := fmt.Sprintf("%.1f%%", step.CompletionRate*100)
		if f.color {
			switch {
			case i == 0:
				// First step, no rate coloring needed.
			case step.CompletionRate >= 0.7:
				rate = Colorize(rate, Green, true)
			case step.CompletionRate >= 0.4:
				rate = Colorize(rate, Yellow, true)
			default:
				rate = Colorize(rate, Red, true)
			}
		}
		users := fmt.Sprintf("%d", step.ActiveUsers)
		table.Append([]string{step.Name, users, rate})
	}
	table.Render()
	return nil
}

func (f *TableFormatter) FormatMetadata(w io.Writer, items []ga.MetadataItem) error {
	table := f.newTable(w, []string{"API Name", "UI Name", "Category", "Type", "Data Type"})
	for _, m := range items {
		name := m.APIName
		if m.Deprecated && f.color {
			name = Colorize(name, Dim, true)
		}
		table.Append([]string{name, m.UIName, m.Category, m.Type, m.DataType})
	}
	table.Render()
	return nil
}

func (f *TableFormatter) FormatAudiences(w io.Writer, audiences []ga.Audience) error {
	table := f.newTable(w, []string{"Name", "Display Name", "Description", "Membership (days)", "Ads Personalization"})
	for _, a := range audiences {
		ads := "No"
		if a.AdsPersonalizationEnabled {
			ads = "Yes"
		}
		table.Append([]string{a.Name, a.DisplayName, a.Description, fmt.Sprintf("%d", a.MembershipDuration), ads})
	}
	table.Render()
	return nil
}

func (f *TableFormatter) FormatCustomDimensions(w io.Writer, dims []ga.CustomDimension) error {
	table := f.newTable(w, []string{"Name", "Parameter", "Display Name", "Scope", "Description"})
	for _, d := range dims {
		table.Append([]string{d.Name, d.ParameterName, d.DisplayName, d.Scope, d.Description})
	}
	table.Render()
	return nil
}

func (f *TableFormatter) FormatCustomMetrics(w io.Writer, metrics []ga.CustomMetric) error {
	table := f.newTable(w, []string{"Name", "Parameter", "Display Name", "Scope", "Unit"})
	for _, m := range metrics {
		table.Append([]string{m.Name, m.ParameterName, m.DisplayName, m.Scope, m.MeasurementUnit})
	}
	table.Render()
	return nil
}

func (f *TableFormatter) FormatKeyValue(w io.Writer, data map[string]string) error {
	// Use ordered keys for consistent output.
	table := f.newTable(w, []string{"Field", "Value"})
	for key, val := range data {
		k := key
		if f.color {
			k = Colorize(key, Bold, true)
		}
		table.Append([]string{k, val})
	}
	table.Render()
	return nil
}

func (f *TableFormatter) FormatAuthStatus(w io.Writer, authenticated bool, email string, expiry string, scopes []string) error {
	status := "Not Authenticated"
	if f.color {
		status = Colorize(status, BoldRed, true)
	}
	if authenticated {
		status = "Authenticated"
		if f.color {
			status = Colorize(status, BoldGreen, true)
		}
	}
	fmt.Fprintf(w, "Status: %s\n", status)
	if authenticated {
		fmt.Fprintf(w, "Email:  %s\n", email)
		fmt.Fprintf(w, "Expiry: %s\n", expiry)
		if len(scopes) > 0 {
			fmt.Fprintf(w, "Scopes: %s\n", strings.Join(scopes, ", "))
		}
	}
	return nil
}
