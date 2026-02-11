package ga

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestParseDate(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected string
		wantErr  bool
	}{
		{name: "today", input: "today", expected: "today"},
		{name: "yesterday", input: "yesterday", expected: "yesterday"},
		{name: "7daysAgo", input: "7daysAgo", expected: "7daysAgo"},
		{name: "30daysAgo", input: "30daysAgo", expected: "30daysAgo"},
		{name: "1daysAgo", input: "1daysAgo", expected: "1daysAgo"},
		{name: "365daysAgo", input: "365daysAgo", expected: "365daysAgo"},
		{name: "ISO date", input: "2024-01-15", expected: "2024-01-15"},
		{name: "ISO date leap year", input: "2024-02-29", expected: "2024-02-29"},
		{name: "empty string", input: "", wantErr: true},
		{name: "invalid format", input: "last week", wantErr: true},
		{name: "invalid date", input: "2024-13-01", wantErr: true},
		{name: "wrong format", input: "01/15/2024", wantErr: true},
		{name: "partial date", input: "2024-01", wantErr: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := ParseDate(tt.input)
			if tt.wantErr {
				assert.Error(t, err)
				return
			}
			require.NoError(t, err)
			assert.Equal(t, tt.expected, result)
		})
	}
}

func TestIsRelativeDate(t *testing.T) {
	assert.True(t, IsRelativeDate("today"))
	assert.True(t, IsRelativeDate("yesterday"))
	assert.True(t, IsRelativeDate("7daysAgo"))
	assert.True(t, IsRelativeDate("30daysAgo"))
	assert.True(t, IsRelativeDate("1daysAgo"))

	assert.False(t, IsRelativeDate("2024-01-15"))
	assert.False(t, IsRelativeDate(""))
	assert.False(t, IsRelativeDate("last week"))
	assert.False(t, IsRelativeDate("daysAgo"))
}

func TestResolveDate(t *testing.T) {
	now := time.Now()
	today := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())

	t.Run("today", func(t *testing.T) {
		result, err := ResolveDate("today")
		require.NoError(t, err)
		assert.Equal(t, today, result)
	})

	t.Run("yesterday", func(t *testing.T) {
		result, err := ResolveDate("yesterday")
		require.NoError(t, err)
		assert.Equal(t, today.AddDate(0, 0, -1), result)
	})

	t.Run("7daysAgo", func(t *testing.T) {
		result, err := ResolveDate("7daysAgo")
		require.NoError(t, err)
		assert.Equal(t, today.AddDate(0, 0, -7), result)
	})

	t.Run("ISO date", func(t *testing.T) {
		result, err := ResolveDate("2024-06-15")
		require.NoError(t, err)
		expected := time.Date(2024, 6, 15, 0, 0, 0, 0, time.UTC)
		assert.Equal(t, expected, result)
	})

	t.Run("empty", func(t *testing.T) {
		_, err := ResolveDate("")
		assert.Error(t, err)
	})

	t.Run("invalid", func(t *testing.T) {
		_, err := ResolveDate("not-a-date")
		assert.Error(t, err)
	})
}
