package output

import (
	"encoding/json"
	"fmt"
	"io"

	"github.com/Softorize/gac/internal/ga"
)

// JSONFormatter outputs data as pretty-printed JSON.
type JSONFormatter struct{}

func writeJSON(w io.Writer, v any) error {
	data, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return fmt.Errorf("json marshal: %w", err)
	}
	_, err = fmt.Fprintln(w, string(data))
	return err
}

func (f *JSONFormatter) FormatAccounts(w io.Writer, accounts []ga.Account) error {
	return writeJSON(w, accounts)
}

func (f *JSONFormatter) FormatAccount(w io.Writer, account *ga.Account) error {
	return writeJSON(w, account)
}

func (f *JSONFormatter) FormatProperties(w io.Writer, properties []ga.Property) error {
	return writeJSON(w, properties)
}

func (f *JSONFormatter) FormatProperty(w io.Writer, property *ga.Property) error {
	return writeJSON(w, property)
}

func (f *JSONFormatter) FormatDataStreams(w io.Writer, streams []ga.DataStream) error {
	return writeJSON(w, streams)
}

func (f *JSONFormatter) FormatDataStream(w io.Writer, stream *ga.DataStream) error {
	return writeJSON(w, stream)
}

func (f *JSONFormatter) FormatReport(w io.Writer, result *ga.ReportResult) error {
	type jsonReport struct {
		Headers  []string   `json:"headers"`
		Rows     [][]string `json:"rows"`
		RowCount int64      `json:"row_count"`
		Metadata *struct {
			CurrencyCode          string `json:"currency_code,omitempty"`
			TimeZone              string `json:"time_zone,omitempty"`
			SubjectToThresholding bool   `json:"subject_to_thresholding,omitempty"`
		} `json:"metadata,omitempty"`
	}

	report := jsonReport{
		Headers:  make([]string, len(result.Headers)),
		Rows:     make([][]string, len(result.Rows)),
		RowCount: result.RowCount,
	}
	for i, h := range result.Headers {
		report.Headers[i] = h.Name
	}
	for i, r := range result.Rows {
		report.Rows[i] = r.Values
	}
	if result.Metadata != nil {
		report.Metadata = &struct {
			CurrencyCode          string `json:"currency_code,omitempty"`
			TimeZone              string `json:"time_zone,omitempty"`
			SubjectToThresholding bool   `json:"subject_to_thresholding,omitempty"`
		}{
			CurrencyCode:          result.Metadata.CurrencyCode,
			TimeZone:              result.Metadata.TimeZone,
			SubjectToThresholding: result.Metadata.SubjectToThresholding,
		}
	}
	return writeJSON(w, report)
}

func (f *JSONFormatter) FormatFunnel(w io.Writer, result *ga.FunnelResult) error {
	return writeJSON(w, result.Steps)
}

func (f *JSONFormatter) FormatMetadata(w io.Writer, items []ga.MetadataItem) error {
	return writeJSON(w, items)
}

func (f *JSONFormatter) FormatAudiences(w io.Writer, audiences []ga.Audience) error {
	return writeJSON(w, audiences)
}

func (f *JSONFormatter) FormatCustomDimensions(w io.Writer, dims []ga.CustomDimension) error {
	return writeJSON(w, dims)
}

func (f *JSONFormatter) FormatCustomMetrics(w io.Writer, metrics []ga.CustomMetric) error {
	return writeJSON(w, metrics)
}

func (f *JSONFormatter) FormatKeyValue(w io.Writer, data map[string]string) error {
	return writeJSON(w, data)
}

func (f *JSONFormatter) FormatAuthStatus(w io.Writer, authenticated bool, email string, expiry string, scopes []string) error {
	status := struct {
		Authenticated bool     `json:"authenticated"`
		Email         string   `json:"email,omitempty"`
		Expiry        string   `json:"expiry,omitempty"`
		Scopes        []string `json:"scopes,omitempty"`
	}{
		Authenticated: authenticated,
		Email:         email,
		Expiry:        expiry,
		Scopes:        scopes,
	}
	return writeJSON(w, status)
}
