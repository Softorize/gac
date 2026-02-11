package output

import (
	"io"

	"github.com/Softorize/gac/internal/ga"
)

// Formatter defines the output formatting interface.
type Formatter interface {
	FormatAccounts(w io.Writer, accounts []ga.Account) error
	FormatAccount(w io.Writer, account *ga.Account) error
	FormatProperties(w io.Writer, properties []ga.Property) error
	FormatProperty(w io.Writer, property *ga.Property) error
	FormatDataStreams(w io.Writer, streams []ga.DataStream) error
	FormatDataStream(w io.Writer, stream *ga.DataStream) error
	FormatReport(w io.Writer, result *ga.ReportResult) error
	FormatFunnel(w io.Writer, result *ga.FunnelResult) error
	FormatMetadata(w io.Writer, items []ga.MetadataItem) error
	FormatAudiences(w io.Writer, audiences []ga.Audience) error
	FormatCustomDimensions(w io.Writer, dims []ga.CustomDimension) error
	FormatCustomMetrics(w io.Writer, metrics []ga.CustomMetric) error
	FormatKeyValue(w io.Writer, data map[string]string) error
	FormatAuthStatus(w io.Writer, authenticated bool, email string, expiry string, scopes []string) error
}

// NewFormatter creates a formatter based on format type.
func NewFormatter(format string, colorEnabled bool) Formatter {
	switch format {
	case "json":
		return &JSONFormatter{}
	case "plain":
		return &PlainFormatter{}
	default:
		return &TableFormatter{color: colorEnabled}
	}
}
