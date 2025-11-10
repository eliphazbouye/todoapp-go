package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLoadConfig(t *testing.T) {
	// Test loading with defaults (no config file)
	cfg, err := LoadConfig()
	if err != nil {
		t.Fatalf("LoadConfig() failed: %v", err)
	}

	// Verify default values
	if cfg.Storage.Type != "sqlite" {
		t.Errorf("Expected default storage type 'sqlite', got '%s'", cfg.Storage.Type)
	}
	if cfg.App.Name != "todoapp" {
		t.Errorf("Expected default app name 'todoapp', got '%s'", cfg.App.Name)
	}
	if cfg.App.LogLevel != "info" {
		t.Errorf("Expected default log level 'info', got '%s'", cfg.App.LogLevel)
	}
}

func TestLoadConfigWithFile(t *testing.T) {
	// Create temporary config file
	tmpDir := t.TempDir()
	configFile := filepath.Join(tmpDir, "config.yaml")

	yamlContent := `storage:
  type: file
  data_path: test.db
  file_mode: 0600

app:
  name: testapp
  version: 1.0.0
  log_level: debug
  data_dir: /tmp/testdata
  cache_dir: /tmp/testcache
  max_backups: 10

cli:
  output_format: json
  pagination: 25
  color_output: false
`

	if err := os.WriteFile(configFile, []byte(yamlContent), 0644); err != nil {
		t.Fatal(err)
	}

	// Change to temp directory to test config file discovery
	originalDir, _ := os.Getwd()
	defer os.Chdir(originalDir)
	os.Chdir(tmpDir)

	// Test loading with config file
	cfg, err := LoadConfig()
	if err != nil {
		t.Fatalf("LoadConfig() failed: %v", err)
	}

	// Verify values from config file
	if cfg.Storage.Type != "file" {
		t.Errorf("Expected storage type 'file', got '%s'", cfg.Storage.Type)
	}
	if cfg.Storage.DataPath != "test.db" {
		t.Errorf("Expected data path 'test.db', got '%s'", cfg.Storage.DataPath)
	}
	if cfg.Storage.FileMode != 0600 {
		t.Errorf("Expected file mode 0600, got %o", cfg.Storage.FileMode)
	}
	if cfg.App.Name != "testapp" {
		t.Errorf("Expected app name 'testapp', got '%s'", cfg.App.Name)
	}
	if cfg.App.Version != "1.0.0" {
		t.Errorf("Expected version '1.0.0', got '%s'", cfg.App.Version)
	}
	if cfg.App.LogLevel != "debug" {
		t.Errorf("Expected log level 'debug', got '%s'", cfg.App.LogLevel)
	}
	if cfg.CLI.OutputFormat != "json" {
		t.Errorf("Expected output format 'json', got '%s'", cfg.CLI.OutputFormat)
	}
}

func TestExpandTilde(t *testing.T) {
	home, err := os.UserHomeDir()
	if err != nil {
		t.Skip("Cannot get home directory")
	}

	tests := []struct {
		input    string
		expected string
	}{
		{"~/test", filepath.Join(home, "test")},
		{"/absolute/path", "/absolute/path"},
		{"relative/path", "relative/path"},
	}

	for _, test := range tests {
		result := expandTilde(test.input)
		if result != test.expected {
			t.Errorf("expandTilde(%q) = %q, expected %q", test.input, result, test.expected)
		}
	}
}

func TestContains(t *testing.T) {
	tests := []struct {
		slice    []string
		item     string
		expected bool
	}{
		{[]string{"a", "b", "c"}, "b", true},
		{[]string{"a", "b", "c"}, "d", false},
		{[]string{}, "a", false},
		{nil, "a", false},
	}

	for _, test := range tests {
		result := contains(test.slice, test.item)
		if result != test.expected {
			t.Errorf("contains(%v, %q) = %v, expected %v", test.slice, test.item, result, test.expected)
		}
	}
}

func TestGetEnv(t *testing.T) {
	// Set test environment variable
	os.Setenv("TEST_VAR", "test_value")
	defer os.Unsetenv("TEST_VAR")

	if result := getEnv("TEST_VAR", "default"); result != "test_value" {
		t.Errorf("getEnv() = %q, expected %q", result, "test_value")
	}

	if result := getEnv("NONEXISTENT_VAR", "default"); result != "default" {
		t.Errorf("getEnv() = %q, expected %q", result, "default")
	}
}

func TestGetEnvInt(t *testing.T) {
	// Set test environment variable
	os.Setenv("TEST_INT", "42")
	defer os.Unsetenv("TEST_INT")

	if result := getEnvInt("TEST_INT", 0); result != 42 {
		t.Errorf("getEnvInt() = %d, expected %d", result, 42)
	}

	if result := getEnvInt("NONEXISTENT_INT", 99); result != 99 {
		t.Errorf("getEnvInt() = %d, expected %d", result, 99)
	}

	// Test invalid integer
	os.Setenv("TEST_INVALID_INT", "not_a_number")
	defer os.Unsetenv("TEST_INVALID_INT")

	if result := getEnvInt("TEST_INVALID_INT", 77); result != 77 {
		t.Errorf("getEnvInt() with invalid int = %d, expected %d", result, 77)
	}
}

func TestGetEnvBool(t *testing.T) {
	tests := []struct {
		envValue     string
		defaultValue bool
		expected     bool
	}{
		{"true", false, true},
		{"false", true, false},
		{"1", false, true},
		{"0", true, false},
		{"yes", false, true},
		{"no", true, false},
		{"invalid", true, true}, // Should return default
	}

	for _, test := range tests {
		os.Setenv("TEST_BOOL", test.envValue)
		defer os.Unsetenv("TEST_BOOL")

		result := getEnvBool("TEST_BOOL", test.defaultValue)
		if result != test.expected {
			t.Errorf("getEnvBool(%q, %v) = %v, expected %v", test.envValue, test.defaultValue, result, test.expected)
		}
	}
}
