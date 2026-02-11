package output

import (
	"fmt"
	"io"
	"strings"

	"github.com/Softorize/gac/internal/ga"
)

// PlainFormatter outputs data as tab-separated values.
type PlainFormatter struct{}

func writeTSV(w io.Writer, headers []string, rows [][]string) error {
	if _, err := fmt.Fprintln(w, strings.Join(headers, "\t")); err != nil {
		return err
	}
	for _, row := range rows {
		if _, err := fmt.Fprintln(w, strings.Join(row, "\t")); err != nil {
			return err
		}
	}
	return nil
}

func (f *PlainFormatter) FormatAccounts(w io.Writer, accounts []ga.Account) error {
	rows := make([][]string, len(accounts))
	for i, a := range accounts {
		rows[i] = []string{a.ID, a.DisplayName, a.CreateTime}
	}
	return writeTSV(w, []string{"ID", "Name", "Created"}, rows)
}

func (f *PlainFormatter) FormatAccount(w io.Writer, account *ga.Account) error {
	return f.FormatKeyValue(w, map[string]string{
		"ID":      account.ID,
		"Name":    account.DisplayName,
		"Created": account.CreateTime,
		"Updated": account.UpdateTime,
	})
}

func (f *PlainFormatter) FormatProperties(w io.Writer, properties []ga.Property) error {
	rows := make([][]string, len(properties))
	for i, p := range properties {
		rows[i] = []string{p.ID, p.DisplayName, p.AccountID, p.TimeZone, p.CurrencyCode}
	}
	return writeTSV(w, []string{"ID", "Name", "Account", "TimeZone", "Currency"}, rows)
}

func (f *PlainFormatter) FormatProperty(w io.Writer, property *ga.Property) error {
	return f.FormatKeyValue(w, map[string]string{
		"ID":            property.ID,
		"Name":          property.DisplayName,
		"Account":       property.AccountID,
		"TimeZone":      property.TimeZone,
		"Currency":      property.CurrencyCode,
		"Industry":      property.IndustryCategory,
		"ServiceLevel":  property.ServiceLevel,
		"Created":       property.CreateTime,
		"Updated":       property.UpdateTime,
	})
}

func (f *PlainFormatter) FormatDataStreams(w io.Writer, streams []ga.DataStream) error {
	rows := make([][]string, len(streams))
	for i, s := range streams {
		mid := ""
		uri := ""
		if s.WebStreamData != nil {
			mid = s.WebStreamData.MeasurementID
			uri = s.WebStreamData.DefaultURI
		}
		rows[i] = []string{s.ID, s.DisplayName, s.Type, mid, uri}
	}
	return writeTSV(w, []string{"ID", "Name", "Type", "MeasurementID", "URL"}, rows)
}

func (f *PlainFormatter) FormatDataStream(w io.Writer, stream *ga.DataStream) error {
	data := map[string]string{
		"ID":      stream.ID,
		"Name":    stream.DisplayName,
		"Type":    stream.Type,
		"Created": stream.CreateTime,
		"Updated": stream.UpdateTime,
	}
	if stream.WebStreamData != nil {
		data["MeasurementID"] = stream.WebStreamData.MeasurementID
		data["DefaultURI"] = stream.WebStreamData.DefaultURI
	}
	return f.FormatKeyValue(w, data)
}

func (f *PlainFormatter) FormatReport(w io.Writer, result *ga.ReportResult) error {
	headers := make([]string, len(result.Headers))
	for i, h := range result.Headers {
		headers[i] = h.Name
	}
	rows := make([][]string, len(result.Rows))
	for i, r := range result.Rows {
		rows[i] = r.Values
	}
	return writeTSV(w, headers, rows)
}

func (f *PlainFormatter) FormatFunnel(w io.Writer, result *ga.FunnelResult) error {
	rows := make([][]string, len(result.Steps))
	for i, step := range result.Steps {
		rows[i] = []string{step.Name, fmt.Sprintf("%d", step.ActiveUsers), fmt.Sprintf("%.4f", step.CompletionRate)}
	}
	return writeTSV(w, []string{"Step", "Users", "CompletionRate"}, rows)
}

func (f *PlainFormatter) FormatMetadata(w io.Writer, items []ga.MetadataItem) error {
	rows := make([][]string, len(items))
	for i, m := range items {
		deprecated := ""
		if m.Deprecated {
			deprecated = "deprecated"
		}
		rows[i] = []string{m.APIName, m.UIName, m.Category, m.Type, m.DataType, deprecated}
	}
	return writeTSV(w, []string{"APIName", "UIName", "Category", "Type", "DataType", "Deprecated"}, rows)
}

func (f *PlainFormatter) FormatAudiences(w io.Writer, audiences []ga.Audience) error {
	rows := make([][]string, len(audiences))
	for i, a := range audiences {
		ads := "false"
		if a.AdsPersonalizationEnabled {
			ads = "true"
		}
		rows[i] = []string{a.Name, a.DisplayName, a.Description, fmt.Sprintf("%d", a.MembershipDuration), ads}
	}
	return writeTSV(w, []string{"Name", "DisplayName", "Description", "MembershipDays", "AdsPersonalization"}, rows)
}

func (f *PlainFormatter) FormatCustomDimensions(w io.Writer, dims []ga.CustomDimension) error {
	rows := make([][]string, len(dims))
	for i, d := range dims {
		rows[i] = []string{d.Name, d.ParameterName, d.DisplayName, d.Scope, d.Description}
	}
	return writeTSV(w, []string{"Name", "Parameter", "DisplayName", "Scope", "Description"}, rows)
}

func (f *PlainFormatter) FormatCustomMetrics(w io.Writer, metrics []ga.CustomMetric) error {
	rows := make([][]string, len(metrics))
	for i, m := range metrics {
		rows[i] = []string{m.Name, m.ParameterName, m.DisplayName, m.Scope, m.MeasurementUnit}
	}
	return writeTSV(w, []string{"Name", "Parameter", "DisplayName", "Scope", "Unit"}, rows)
}

func (f *PlainFormatter) FormatKeyValue(w io.Writer, data map[string]string) error {
	for key, val := range data {
		if _, err := fmt.Fprintf(w, "%s\t%s\n", key, val); err != nil {
			return err
		}
	}
	return nil
}

func (f *PlainFormatter) FormatAuthStatus(w io.Writer, authenticated bool, email string, expiry string, scopes []string) error {
	status := "false"
	if authenticated {
		status = "true"
	}
	fmt.Fprintf(w, "authenticated\t%s\n", status)
	if authenticated {
		fmt.Fprintf(w, "email\t%s\n", email)
		fmt.Fprintf(w, "expiry\t%s\n", expiry)
		if len(scopes) > 0 {
			fmt.Fprintf(w, "scopes\t%s\n", strings.Join(scopes, ","))
		}
	}
	return nil
}
