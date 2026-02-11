package output

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"

	"github.com/Softorize/gac/internal/ga"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

var testAccounts = []ga.Account{
	{ID: "123", DisplayName: "Test Account", CreateTime: "2024-01-01", UpdateTime: "2024-06-01"},
	{ID: "456", DisplayName: "Another Account", CreateTime: "2024-02-01", UpdateTime: "2024-07-01"},
}

var testReport = &ga.ReportResult{
	Headers: []ga.Header{
		{Name: "country", Type: "DIMENSION"},
		{Name: "activeUsers", Type: "METRIC"},
	},
	Rows: []ga.Row{
		{Values: []string{"US", "1500"}},
		{Values: []string{"UK", "800"}},
		{Values: []string{"DE", "450"}},
	},
	RowCount: 3,
}

func TestNewFormatter(t *testing.T) {
	t.Run("json", func(t *testing.T) {
		f := NewFormatter("json", false)
		_, ok := f.(*JSONFormatter)
		assert.True(t, ok)
	})

	t.Run("plain", func(t *testing.T) {
		f := NewFormatter("plain", false)
		_, ok := f.(*PlainFormatter)
		assert.True(t, ok)
	})

	t.Run("table", func(t *testing.T) {
		f := NewFormatter("table", false)
		_, ok := f.(*TableFormatter)
		assert.True(t, ok)
	})

	t.Run("default is table", func(t *testing.T) {
		f := NewFormatter("", false)
		_, ok := f.(*TableFormatter)
		assert.True(t, ok)
	})
}

func TestJSONFormatterAccounts(t *testing.T) {
	f := &JSONFormatter{}
	var buf bytes.Buffer
	err := f.FormatAccounts(&buf, testAccounts)
	require.NoError(t, err)

	var result []map[string]interface{}
	err = json.Unmarshal(buf.Bytes(), &result)
	require.NoError(t, err)
	assert.Len(t, result, 2)
	assert.Equal(t, "123", result[0]["ID"])
	assert.Equal(t, "Test Account", result[0]["DisplayName"])
}

func TestJSONFormatterReport(t *testing.T) {
	f := &JSONFormatter{}
	var buf bytes.Buffer
	err := f.FormatReport(&buf, testReport)
	require.NoError(t, err)

	var result map[string]interface{}
	err = json.Unmarshal(buf.Bytes(), &result)
	require.NoError(t, err)
	assert.Contains(t, result, "headers")
	assert.Contains(t, result, "rows")
	assert.Contains(t, result, "row_count")
}

func TestPlainFormatterAccounts(t *testing.T) {
	f := &PlainFormatter{}
	var buf bytes.Buffer
	err := f.FormatAccounts(&buf, testAccounts)
	require.NoError(t, err)

	lines := strings.Split(strings.TrimSpace(buf.String()), "\n")
	assert.GreaterOrEqual(t, len(lines), 3) // header + 2 rows
	assert.Contains(t, lines[0], "ID")
}

func TestPlainFormatterReport(t *testing.T) {
	f := &PlainFormatter{}
	var buf bytes.Buffer
	err := f.FormatReport(&buf, testReport)
	require.NoError(t, err)

	lines := strings.Split(strings.TrimSpace(buf.String()), "\n")
	assert.GreaterOrEqual(t, len(lines), 4) // header + 3 rows
	assert.Contains(t, lines[0], "country")
	assert.Contains(t, lines[1], "US")
}

func TestTableFormatterAccounts(t *testing.T) {
	f := &TableFormatter{color: false}
	var buf bytes.Buffer
	err := f.FormatAccounts(&buf, testAccounts)
	require.NoError(t, err)

	output := buf.String()
	assert.Contains(t, output, "123")
	assert.Contains(t, output, "Test Account")
	assert.Contains(t, output, "456")
}

func TestTableFormatterReport(t *testing.T) {
	f := &TableFormatter{color: false}
	var buf bytes.Buffer
	err := f.FormatReport(&buf, testReport)
	require.NoError(t, err)

	output := buf.String()
	assert.Contains(t, output, "country")
	assert.Contains(t, output, "activeUsers")
	assert.Contains(t, output, "US")
	assert.Contains(t, output, "1500")
}

func TestFormatterAuthStatus(t *testing.T) {
	formatters := []struct {
		name string
		f    Formatter
	}{
		{"json", &JSONFormatter{}},
		{"plain", &PlainFormatter{}},
		{"table", &TableFormatter{color: false}},
	}

	for _, tt := range formatters {
		t.Run(tt.name, func(t *testing.T) {
			var buf bytes.Buffer
			err := tt.f.FormatAuthStatus(&buf, true, "user@example.com", "2024-12-31", []string{"analytics.readonly"})
			require.NoError(t, err)
			assert.NotEmpty(t, buf.String())
		})
	}
}

func TestColorize(t *testing.T) {
	t.Run("enabled", func(t *testing.T) {
		result := Colorize("hello", Red, true)
		assert.Equal(t, Red+"hello"+Reset, result)
	})

	t.Run("disabled", func(t *testing.T) {
		result := Colorize("hello", Red, false)
		assert.Equal(t, "hello", result)
	})
}

func TestParseColorMode(t *testing.T) {
	assert.Equal(t, ColorAlways, ParseColorMode("always"))
	assert.Equal(t, ColorNever, ParseColorMode("never"))
	assert.Equal(t, ColorAuto, ParseColorMode("auto"))
	assert.Equal(t, ColorAuto, ParseColorMode(""))
	assert.Equal(t, ColorAuto, ParseColorMode("something"))
}
