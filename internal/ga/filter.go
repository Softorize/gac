package ga

import (
	"fmt"
	"strings"
)

// FilterOperator represents a comparison operator in a filter expression.
type FilterOperator int

const (
	OpEquals FilterOperator = iota
	OpNotEquals
	OpContains
	OpNotContains
	OpRegex
	OpNotRegex
	OpGreaterThan
	OpLessThan
	OpGreaterThanOrEqual
	OpLessThanOrEqual
)

// FilterExpression represents a parsed filter condition.
type FilterExpression struct {
	Field    string
	Operator FilterOperator
	Value    string
}

// operatorTokens maps string operators to FilterOperator, ordered longest-first
// so that ">=" is matched before ">".
var operatorTokens = []struct {
	token string
	op    FilterOperator
}{
	{"not_contains", OpNotContains},
	{"contains", OpContains},
	{">=", OpGreaterThanOrEqual},
	{"<=", OpLessThanOrEqual},
	{"!=", OpNotEquals},
	{"=~", OpRegex},
	{"!~", OpNotRegex},
	{"==", OpEquals},
	{">", OpGreaterThan},
	{"<", OpLessThan},
}

// ParseFilter parses a single filter expression like "country==US".
func ParseFilter(expr string) (FilterExpression, error) {
	expr = strings.TrimSpace(expr)
	if expr == "" {
		return FilterExpression{}, fmt.Errorf("empty filter expression")
	}

	for _, ot := range operatorTokens {
		idx := strings.Index(expr, ot.token)
		if idx < 0 {
			continue
		}

		field := strings.TrimSpace(expr[:idx])
		value := strings.TrimSpace(expr[idx+len(ot.token):])

		if field == "" {
			return FilterExpression{}, fmt.Errorf("missing field name in filter: %q", expr)
		}

		return FilterExpression{
			Field:    field,
			Operator: ot.op,
			Value:    value,
		}, nil
	}

	return FilterExpression{}, fmt.Errorf("no valid operator found in filter: %q", expr)
}

// ParseFilters parses comma-separated AND filter expressions.
func ParseFilters(expr string) ([]FilterExpression, error) {
	expr = strings.TrimSpace(expr)
	if expr == "" {
		return nil, nil
	}

	parts := strings.Split(expr, ",")
	filters := make([]FilterExpression, 0, len(parts))
	for _, part := range parts {
		f, err := ParseFilter(part)
		if err != nil {
			return nil, err
		}
		filters = append(filters, f)
	}
	return filters, nil
}
