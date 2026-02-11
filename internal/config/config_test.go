package config

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestConfigLoadDefaults(t *testing.T) {
	// Point to a non-existent config file.
	t.Setenv("GAC_CONFIG_DIR", t.TempDir())

	cfg, err := Load()
	require.NoError(t, err)
	assert.Equal(t, DefaultOutputFormat, cfg.OutputFormat)
	assert.Equal(t, DefaultColorMode, cfg.ColorMode)
	assert.Equal(t, DefaultOAuthPort, cfg.OAuthPort)
	assert.Equal(t, "", cfg.DefaultAccount)
	assert.Equal(t, "", cfg.DefaultProperty)
}

func TestConfigSaveAndLoad(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("GAC_CONFIG_DIR", dir)

	cfg, err := Load()
	require.NoError(t, err)

	cfg.DefaultProperty = "123456789"
	cfg.DefaultAccount = "987654321"
	cfg.OutputFormat = "json"

	err = cfg.Save()
	require.NoError(t, err)

	// Verify file exists.
	_, err = os.Stat(filepath.Join(dir, "config.yaml"))
	require.NoError(t, err)

	// Reload and verify.
	cfg2, err := Load()
	require.NoError(t, err)
	assert.Equal(t, "123456789", cfg2.DefaultProperty)
	assert.Equal(t, "987654321", cfg2.DefaultAccount)
	assert.Equal(t, "json", cfg2.OutputFormat)
}

func TestConfigGetSet(t *testing.T) {
	t.Setenv("GAC_CONFIG_DIR", t.TempDir())
	cfg, err := Load()
	require.NoError(t, err)

	t.Run("set and get valid keys", func(t *testing.T) {
		require.NoError(t, cfg.Set("default_property", "12345"))
		val, err := cfg.Get("default_property")
		require.NoError(t, err)
		assert.Equal(t, "12345", val)
	})

	t.Run("set invalid output format", func(t *testing.T) {
		err := cfg.Set("output_format", "xml")
		assert.Error(t, err)
	})

	t.Run("set valid output format", func(t *testing.T) {
		require.NoError(t, cfg.Set("output_format", "json"))
		val, err := cfg.Get("output_format")
		require.NoError(t, err)
		assert.Equal(t, "json", val)
	})

	t.Run("set invalid color mode", func(t *testing.T) {
		err := cfg.Set("color_mode", "rainbow")
		assert.Error(t, err)
	})

	t.Run("set valid color mode", func(t *testing.T) {
		require.NoError(t, cfg.Set("color_mode", "never"))
		val, err := cfg.Get("color_mode")
		require.NoError(t, err)
		assert.Equal(t, "never", val)
	})

	t.Run("set invalid port", func(t *testing.T) {
		assert.Error(t, cfg.Set("oauth_port", "abc"))
		assert.Error(t, cfg.Set("oauth_port", "0"))
		assert.Error(t, cfg.Set("oauth_port", "99999"))
	})

	t.Run("set valid port", func(t *testing.T) {
		require.NoError(t, cfg.Set("oauth_port", "9090"))
		val, err := cfg.Get("oauth_port")
		require.NoError(t, err)
		assert.Equal(t, "9090", val)
	})

	t.Run("unknown key get", func(t *testing.T) {
		_, err := cfg.Get("nonexistent")
		assert.Error(t, err)
	})

	t.Run("unknown key set", func(t *testing.T) {
		err := cfg.Set("nonexistent", "value")
		assert.Error(t, err)
	})
}

func TestConfigEnvOverrides(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("GAC_CONFIG_DIR", dir)
	t.Setenv("GAC_DEFAULT_PROPERTY", "env-prop-123")
	t.Setenv("GAC_DEFAULT_ACCOUNT", "env-acct-456")
	t.Setenv("GAC_OUTPUT_FORMAT", "plain")
	t.Setenv("GAC_COLOR", "never")

	cfg, err := Load()
	require.NoError(t, err)
	assert.Equal(t, "env-prop-123", cfg.DefaultProperty)
	assert.Equal(t, "env-acct-456", cfg.DefaultAccount)
	assert.Equal(t, "plain", cfg.OutputFormat)
	assert.Equal(t, "never", cfg.ColorMode)
}

func TestConfigList(t *testing.T) {
	t.Setenv("GAC_CONFIG_DIR", t.TempDir())
	cfg, err := Load()
	require.NoError(t, err)

	list := cfg.List()
	assert.Contains(t, list, "default_account")
	assert.Contains(t, list, "default_property")
	assert.Contains(t, list, "output_format")
	assert.Contains(t, list, "color_mode")
	assert.Contains(t, list, "oauth_port")
	assert.Equal(t, 5, len(list))
}

func TestValidKeys(t *testing.T) {
	keys := ValidKeys()
	assert.Equal(t, 5, len(keys))
	assert.Contains(t, keys, "default_account")
	assert.Contains(t, keys, "default_property")
	assert.Contains(t, keys, "output_format")
	assert.Contains(t, keys, "color_mode")
	assert.Contains(t, keys, "oauth_port")
}

func TestConfigDir(t *testing.T) {
	t.Run("custom dir via env", func(t *testing.T) {
		t.Setenv("GAC_CONFIG_DIR", "/custom/dir")
		assert.Equal(t, "/custom/dir", Dir())
	})
}
