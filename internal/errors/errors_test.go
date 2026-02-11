package errors

import (
	"fmt"
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"google.golang.org/api/googleapi"
)

func TestGacError(t *testing.T) {
	t.Run("error message without wrapped error", func(t *testing.T) {
		err := New("something failed", ExitGeneral)
		assert.Equal(t, "something failed", err.Error())
		assert.Equal(t, ExitGeneral, err.ExitCode)
		assert.Nil(t, err.Unwrap())
	})

	t.Run("error message with wrapped error", func(t *testing.T) {
		inner := fmt.Errorf("connection refused")
		err := Wrap("API call failed", inner, ExitNetwork)
		assert.Equal(t, "API call failed: connection refused", err.Error())
		assert.Equal(t, ExitNetwork, err.ExitCode)
		assert.Equal(t, inner, err.Unwrap())
	})

	t.Run("with hint", func(t *testing.T) {
		err := New("not authenticated", ExitAuth).WithHint("Run 'gac auth login'")
		assert.Equal(t, "Run 'gac auth login'", err.Hint)
	})
}

func TestFromGoogleAPIError(t *testing.T) {
	t.Run("nil error", func(t *testing.T) {
		assert.Nil(t, FromGoogleAPIError(nil))
	})

	t.Run("401 unauthorized", func(t *testing.T) {
		apiErr := &googleapi.Error{Code: http.StatusUnauthorized}
		err := FromGoogleAPIError(apiErr)
		require.NotNil(t, err)
		assert.Equal(t, ExitAuth, err.ExitCode)
		assert.Contains(t, err.Hint, "auth login")
	})

	t.Run("403 forbidden", func(t *testing.T) {
		apiErr := &googleapi.Error{Code: http.StatusForbidden}
		err := FromGoogleAPIError(apiErr)
		require.NotNil(t, err)
		assert.Equal(t, ExitPermission, err.ExitCode)
	})

	t.Run("404 not found", func(t *testing.T) {
		apiErr := &googleapi.Error{Code: http.StatusNotFound}
		err := FromGoogleAPIError(apiErr)
		require.NotNil(t, err)
		assert.Equal(t, ExitNotFound, err.ExitCode)
	})

	t.Run("429 rate limited", func(t *testing.T) {
		apiErr := &googleapi.Error{Code: http.StatusTooManyRequests}
		err := FromGoogleAPIError(apiErr)
		require.NotNil(t, err)
		assert.Equal(t, ExitQuota, err.ExitCode)
		assert.Contains(t, err.Hint, "quota")
	})

	t.Run("500 server error", func(t *testing.T) {
		apiErr := &googleapi.Error{Code: http.StatusInternalServerError}
		err := FromGoogleAPIError(apiErr)
		require.NotNil(t, err)
		assert.Equal(t, ExitGeneral, err.ExitCode)
	})

	t.Run("non-google error", func(t *testing.T) {
		err := FromGoogleAPIError(fmt.Errorf("network timeout"))
		require.NotNil(t, err)
		assert.Equal(t, ExitNetwork, err.ExitCode)
	})
}

func TestExitCodeFrom(t *testing.T) {
	t.Run("GacError", func(t *testing.T) {
		err := New("test", ExitQuota)
		assert.Equal(t, ExitQuota, ExitCodeFrom(err))
	})

	t.Run("plain error", func(t *testing.T) {
		err := fmt.Errorf("some error")
		assert.Equal(t, ExitGeneral, ExitCodeFrom(err))
	})

	t.Run("wrapped GacError", func(t *testing.T) {
		inner := New("inner", ExitAuth)
		wrapped := fmt.Errorf("outer: %w", inner)
		assert.Equal(t, ExitAuth, ExitCodeFrom(wrapped))
	})
}

func TestHintFrom(t *testing.T) {
	t.Run("with hint", func(t *testing.T) {
		err := New("test", ExitAuth).WithHint("do something")
		assert.Equal(t, "do something", HintFrom(err))
	})

	t.Run("without hint", func(t *testing.T) {
		err := New("test", ExitGeneral)
		assert.Equal(t, "", HintFrom(err))
	})

	t.Run("plain error", func(t *testing.T) {
		err := fmt.Errorf("plain")
		assert.Equal(t, "", HintFrom(err))
	})
}
