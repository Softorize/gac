package cmd

import (
	"context"
	"fmt"
	"os"
	"time"

	"github.com/Softorize/gac/internal/auth"
)

// AuthCmd groups all authentication subcommands.
type AuthCmd struct {
	Login          AuthLoginCmd          `cmd:"" help:"Authenticate with Google Analytics via browser."`
	Logout         AuthLogoutCmd         `cmd:"" help:"Remove stored credentials."`
	Status         AuthStatusCmd         `cmd:"" help:"Show current authentication status."`
	ServiceAccount AuthServiceAccountCmd `cmd:"" help:"Manage service account authentication."`
}

// AuthLoginCmd performs browser-based OAuth2 login.
type AuthLoginCmd struct {
	Scopes []string `help:"OAuth2 scopes to request." default:"https://www.googleapis.com/auth/analytics.readonly"`
	Port   int      `help:"Local port for OAuth callback." default:"8085"`
}

// Run executes the login flow.
func (c *AuthLoginCmd) Run(ctx *Context) error {
	fmt.Println("Opening browser for authentication...")

	token, err := auth.BrowserLogin(c.Port, c.Scopes)
	if err != nil {
		return fmt.Errorf("login failed: %w", err)
	}

	if err := auth.StoreToken(token); err != nil {
		return fmt.Errorf("storing token: %w", err)
	}

	fmt.Println("Authentication successful.")
	return nil
}

// AuthLogoutCmd removes stored credentials.
type AuthLogoutCmd struct{}

// Run removes stored tokens.
func (c *AuthLogoutCmd) Run(ctx *Context) error {
	if err := auth.RemoveToken(); err != nil {
		return fmt.Errorf("logout failed: %w", err)
	}
	fmt.Println("Logged out successfully.")
	return nil
}

// AuthStatusCmd displays the current authentication status.
type AuthStatusCmd struct{}

// Run checks and displays the auth status.
func (c *AuthStatusCmd) Run(ctx *Context) error {
	token, err := auth.LoadToken()
	if err != nil {
		fmt.Println("Status: not authenticated")
		fmt.Println("Run 'gac auth login' to authenticate.")
		return nil
	}

	fmt.Println("Status: authenticated")
	if token.Expiry.IsZero() {
		fmt.Println("Expiry: none (non-expiring token)")
	} else if token.Expiry.Before(time.Now()) {
		fmt.Printf("Expiry: %s (expired, will auto-refresh)\n", token.Expiry.Format(time.RFC3339))
	} else {
		fmt.Printf("Expiry: %s\n", token.Expiry.Format(time.RFC3339))
	}
	fmt.Printf("Type:   %s\n", token.TokenType)

	return nil
}

// AuthServiceAccountCmd manages service account authentication.
type AuthServiceAccountCmd struct {
	Set AuthServiceAccountSetCmd `cmd:"" help:"Set the service account key file."`
}

// AuthServiceAccountSetCmd sets the service account key file path.
type AuthServiceAccountSetCmd struct {
	KeyFile string `arg:"" help:"Path to the service account JSON key file."`
}

// Run validates and stores the service account key file path.
func (c *AuthServiceAccountSetCmd) Run(ctx *Context) error {
	info, err := os.Stat(c.KeyFile)
	if err != nil {
		return fmt.Errorf("key file not found: %w", err)
	}
	if info.IsDir() {
		return fmt.Errorf("key file path is a directory, not a file")
	}

	// Test that the key file is valid by creating a token source.
	_, err = auth.ServiceAccountTokenSource(
		context.Background(),
		c.KeyFile,
		[]string{auth.ScopeAnalyticsReadonly},
	)
	if err != nil {
		return fmt.Errorf("invalid service account key: %w", err)
	}

	if err := auth.StoreServiceAccountPath(c.KeyFile); err != nil {
		return fmt.Errorf("storing service account path: %w", err)
	}

	fmt.Println("Service account configured successfully.")
	return nil
}
