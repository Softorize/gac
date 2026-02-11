package auth

import (
	"context"
	"fmt"
	"os"
	"path/filepath"

	"golang.org/x/oauth2"
	"golang.org/x/oauth2/google"

	"github.com/Softorize/gac/internal/config"
)

// ServiceAccountTokenSource creates an OAuth2 token source from a service account JSON key file.
func ServiceAccountTokenSource(ctx context.Context, keyFile string, scopes []string) (oauth2.TokenSource, error) {
	data, err := os.ReadFile(keyFile)
	if err != nil {
		return nil, fmt.Errorf("reading service account key file: %w", err)
	}

	creds, err := google.CredentialsFromJSON(ctx, data, scopes...)
	if err != nil {
		return nil, fmt.Errorf("parsing service account credentials: %w", err)
	}

	return creds.TokenSource, nil
}

// StoreServiceAccountPath saves the service account key file path to the config directory.
func StoreServiceAccountPath(path string) error {
	dir := config.Dir()
	if err := os.MkdirAll(dir, 0700); err != nil {
		return fmt.Errorf("creating config dir: %w", err)
	}

	dst := serviceAccountConfigPath()
	if err := os.WriteFile(dst, []byte(path), 0600); err != nil {
		return fmt.Errorf("writing service account path: %w", err)
	}
	return nil
}

// LoadServiceAccountPath loads the stored service account key file path.
func LoadServiceAccountPath() (string, error) {
	data, err := os.ReadFile(serviceAccountConfigPath())
	if err != nil {
		return "", fmt.Errorf("reading service account path: %w", err)
	}
	return string(data), nil
}

func serviceAccountConfigPath() string {
	return filepath.Join(config.Dir(), "service-account.json")
}
