package ga

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestParseFilter(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected FilterExpression
		wantErr  bool
	}{
		{
			name:     "equals",
			input:    "country==US",
			expected: FilterExpression{Field: "country", Operator: OpEquals, Value: "US"},
		},
		{
			name:     "not equals",
			input:    "country!=US",
			expected: FilterExpression{Field: "country", Operator: OpNotEquals, Value: "US"},
		},
		{
			name:     "regex match",
			input:    "pagePath=~/blog/.*",
			expected: FilterExpression{Field: "pagePath", Operator: OpRegex, Value: "/blog/.*"},
		},
		{
			name:     "regex not match",
			input:    "pagePath!~/admin/.*",
			expected: FilterExpression{Field: "pagePath", Operator: OpNotRegex, Value: "/admin/.*"},
		},
		{
			name:     "greater than",
			input:    "sessions>100",
			expected: FilterExpression{Field: "sessions", Operator: OpGreaterThan, Value: "100"},
		},
		{
			name:     "less than",
			input:    "sessions<50",
			expected: FilterExpression{Field: "sessions", Operator: OpLessThan, Value: "50"},
		},
		{
			name:     "greater than or equal",
			input:    "sessions>=100",
			expected: FilterExpression{Field: "sessions", Operator: OpGreaterThanOrEqual, Value: "100"},
		},
		{
			name:     "less than or equal",
			input:    "sessions<=50",
			expected: FilterExpression{Field: "sessions", Operator: OpLessThanOrEqual, Value: "50"},
		},
		{
			name:     "contains",
			input:    "pagePath contains blog",
			expected: FilterExpression{Field: "pagePath", Operator: OpContains, Value: "blog"},
		},
		{
			name:     "not_contains",
			input:    "pagePath not_contains admin",
			expected: FilterExpression{Field: "pagePath", Operator: OpNotContains, Value: "admin"},
		},
		{
			name:     "whitespace trimmed",
			input:    "  country == US  ",
			expected: FilterExpression{Field: "country", Operator: OpEquals, Value: "US"},
		},
		{
			name:     "empty value",
			input:    "country==",
			expected: FilterExpression{Field: "country", Operator: OpEquals, Value: ""},
		},
		{
			name:    "empty string",
			input:   "",
			wantErr: true,
		},
		{
			name:    "no operator",
			input:   "country US",
			wantErr: true,
		},
		{
			name:    "missing field",
			input:   "==US",
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := ParseFilter(tt.input)
			if tt.wantErr {
				assert.Error(t, err)
				return
			}
			require.NoError(t, err)
			assert.Equal(t, tt.expected, result)
		})
	}
}

func TestParseFilters(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected []FilterExpression
		wantErr  bool
	}{
		{
			name:     "single filter",
			input:    "country==US",
			expected: []FilterExpression{{Field: "country", Operator: OpEquals, Value: "US"}},
		},
		{
			name:  "multiple AND filters",
			input: "country==US,city==NYC",
			expected: []FilterExpression{
				{Field: "country", Operator: OpEquals, Value: "US"},
				{Field: "city", Operator: OpEquals, Value: "NYC"},
			},
		},
		{
			name:     "empty string",
			input:    "",
			expected: nil,
		},
		{
			name:    "invalid filter in list",
			input:   "country==US,invalid",
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := ParseFilters(tt.input)
			if tt.wantErr {
				assert.Error(t, err)
				return
			}
			require.NoError(t, err)
			assert.Equal(t, tt.expected, result)
		})
	}
}

func TestOperatorPrecedence(t *testing.T) {
	// ">=" should be matched before ">"
	f, err := ParseFilter("sessions>=100")
	require.NoError(t, err)
	assert.Equal(t, OpGreaterThanOrEqual, f.Operator)

	// "<=" should be matched before "<"
	f, err = ParseFilter("sessions<=100")
	require.NoError(t, err)
	assert.Equal(t, OpLessThanOrEqual, f.Operator)

	// "!=" should be matched correctly
	f, err = ParseFilter("country!=US")
	require.NoError(t, err)
	assert.Equal(t, OpNotEquals, f.Operator)
}
