package ga

import (
	"fmt"
	"regexp"
	"strconv"
	"time"
)

var daysAgoRe = regexp.MustCompile(`^(\d+)daysAgo$`)

// ParseDate parses a date string that can be:
//   - Relative: "today", "yesterday", "NdaysAgo" (e.g., "7daysAgo", "30daysAgo")
//   - ISO format: "2024-01-15"
//
// GA4 relative date strings ("today", "yesterday", "NdaysAgo") are passed
// through as-is since the API accepts them directly. ISO dates are validated
// and returned in "YYYY-MM-DD" format.
func ParseDate(input string) (string, error) {
	if input == "" {
		return "", fmt.Errorf("empty date string")
	}

	if IsRelativeDate(input) {
		return input, nil
	}

	t, err := time.Parse("2006-01-02", input)
	if err != nil {
		return "", fmt.Errorf("invalid date %q: expected YYYY-MM-DD or relative format (today, yesterday, NdaysAgo)", input)
	}
	return t.Format("2006-01-02"), nil
}

// IsRelativeDate checks if a date string is a GA4 relative date.
func IsRelativeDate(input string) bool {
	switch input {
	case "today", "yesterday":
		return true
	}
	return daysAgoRe.MatchString(input)
}

// ResolveDate resolves a date string to a concrete time.Time.
// Unlike ParseDate, this always returns a resolved date, converting
// relative dates using the current time.
func ResolveDate(input string) (time.Time, error) {
	if input == "" {
		return time.Time{}, fmt.Errorf("empty date string")
	}

	now := time.Now()
	today := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())

	switch input {
	case "today":
		return today, nil
	case "yesterday":
		return today.AddDate(0, 0, -1), nil
	}

	if m := daysAgoRe.FindStringSubmatch(input); m != nil {
		n, err := strconv.Atoi(m[1])
		if err != nil {
			return time.Time{}, fmt.Errorf("invalid daysAgo value: %q", input)
		}
		return today.AddDate(0, 0, -n), nil
	}

	t, err := time.Parse("2006-01-02", input)
	if err != nil {
		return time.Time{}, fmt.Errorf("invalid date %q: expected YYYY-MM-DD or relative format", input)
	}
	return t, nil
}
