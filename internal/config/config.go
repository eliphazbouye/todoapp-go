// config.go - Configuration management
package config

import (
	// Standard library imports
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"gopkg.in/yaml.v3"
	// External imports
)

var ErrConfigNotFound = errors.New("no config file found")

var projectRoot string

func init() {
	// Find project root by searching upwards for go.mod from the current working directory.
	// This is more reliable than using os.Executable() when running with `go run`.
	path, err := os.Getwd()
	if err != nil {
		return
	}

	for {
		if _, err := os.Stat(filepath.Join(path, "go.mod")); err == nil {
			projectRoot = path
			return
		}
		parent := filepath.Dir(path)
		if parent == path {
			// Reached root directory, go.mod not found
			return
		}
		path = parent
	}
}

// Config represents the application configuration
type Config struct {
	// Data storage configuration
	// TODO: Support multiple storage backends
	Storage struct {
		// File-based storage settings
		// TODO: Support environment variable overrides
		// TODO: Support config file overrides
		Type     string `yaml:"type"`      // "file", "sqlite", "postgresql"
		DataPath string `yaml:"data_path"` // Path to data file
		FileMode int    `yaml:"file_mode"` // File permissions
	} `yaml:"storage"`

	// Application settings
	App struct {
		// Application metadata
		// TODO: Load from build-time variables
		Name        string `yaml:"name"`
		Version     string `yaml:"version"`
		Description string `yaml:"description"`

		// Runtime settings
		// TODO: Support different log levels
		// TODO: Support custom log format
		LogLevel   string `yaml:"log_level"`   // "debug", "info", "warn", "error"
		DataDir    string `yaml:"data_dir"`    // Application data directory
		CacheDir   string `yaml:"cache_dir"`   // Cache directory
		MaxBackups int    `yaml:"max_backups"` // Maximum backup files
	} `yaml:"app"`

	// CLI settings
	CLI struct {
		// TODO: Support custom command aliases
		// TODO: Support custom output formats
		// TODO: Support custom pagination
		OutputFormat string `yaml:"output_format"` // "table", "json", "yaml"
		Pagination   int    `yaml:"pagination"`    // Items per page
		ColorOutput  bool   `yaml:"color_output"`  // Enable colored output
	} `yaml:"cli"`
}

// CreateDefaultConfigFile copies the root config.yaml to the user's config directory.
func CreateDefaultConfigFile() error {
	if projectRoot == "" {
		// This can happen if the app is run from a location where go.mod cannot be found in parent dirs.
		return fmt.Errorf("project root not found, cannot locate source for default config")
	}
	sourcePath := filepath.Join(projectRoot, "config.yaml")

	home, err := os.UserHomeDir()
	if err != nil {
		return fmt.Errorf("could not get user home directory: %w", err)
	}
	destDir := filepath.Join(home, ".todoapp")
	destPath := filepath.Join(destDir, "config.yaml")

	// Check if file already exists.
	if _, err := os.Stat(destPath); err == nil {
		fmt.Printf("Configuration file already exists at %s. Nothing to do.\n", destPath)
		return nil // Already exists, nothing to do.
	}

	fmt.Printf("Creating default configuration at %s\n", destPath)

	// Ensure destination directory exists.
	if err := os.MkdirAll(destDir, 0755); err != nil {
		return fmt.Errorf("could not create config directory %s: %w", destDir, err)
	}

	// Read source config from the project root.
	sourceData, err := os.ReadFile(sourcePath)
	if err != nil {
		return fmt.Errorf("could not read source config %s: %w", sourcePath, err)
	}

	// Write destination config.
	if err := os.WriteFile(destPath, sourceData, 0644); err != nil {
		return fmt.Errorf("could not write destination config %s: %w", destPath, err)
	}

	return nil
}

// LoadConfig loads configuration from multiple sources
func LoadConfig(customPath string) (*Config, error) {
	// Step 1: Find config file, or create a default one.
	configFile, err := findConfigFile(customPath)
	if err != nil {
		if errors.Is(err, ErrConfigNotFound) {
			// Only create default if no custom path was given
			if customPath == "" {
				if err := CreateDefaultConfigFile(); err != nil {
					return nil, err
				}
				// Retry finding the config file.
				configFile, err = findConfigFile("")
				if err != nil {
					return nil, fmt.Errorf("failed to find config file after creating default: %w", err)
				}
			} else {
				return nil, err // Return original "not found" error for custom path
			}
		} else {
			// This would be for a custom path that wasn't found.
			return nil, err
		}
	}

	// Step 2: Load from config file
	cfg, err := loadYAMLConfig(configFile)
	if err != nil {
		return nil, fmt.Errorf("failed to load config file: %w", err)
	}

	// Step 3: Override with environment variables
	overrideWithEnv(cfg)

	// Step 4: Normalize and validate
	normalizeConfig(cfg)

	return cfg, cfg.Validate()
}

// findConfigFile searches for config file in standard locations
func findConfigFile(customPath string) (string, error) {
	// Priority 1: Custom path from flag
	if customPath != "" {
		path := expandPath(customPath)
		if fileExists(path) {
			return path, nil
		}
		return "", fmt.Errorf("config file not found at specified path: %s", customPath)
	}

	// Priority 2-5: S;tandard locations
	locations := []string{
		"./config.yaml",
		"./config.yml",
		"~/.todoapp/config.yaml",
		"~/.todoapp/config.yml",
		"/etc/todoapp/config.yaml",
		"/etc/todoapp/config.yml",
	}

	for _, location := range locations {
		expandedPath := expandPath(location)
		if fileExists(expandedPath) {
			return expandedPath, nil
		}
	}

	return "", ErrConfigNotFound
}

// loadYAMLConfig loads and parses YAML config file
func loadYAMLConfig(filename string) (*Config, error) {
	data, err := os.ReadFile(filename)
	if err != nil {
		return nil, fmt.Errorf("failed to read config file: %w", err)
	}

	var cfg Config
	if err := yaml.Unmarshal(data, &cfg); err != nil {
		return nil, fmt.Errorf("failed to parse YAML config: %w", err)
	}

	return &cfg, nil
}

// fileExists checks if a file exists and is readable
func fileExists(path string) bool {
	_, err := os.Stat(path)
	return err == nil
}

// Validate validates the configuration
// TODO: Check storage type is supported
// TODO: Check data path is valid
// TODO: Check file permissions are valid
// TODO: Check log level is valid
// TODO: Check output format is supported
// TODO: Return validation errors
func (c *Config) Validate() error {
	// TODO: Validate storage configuration
	if c.Storage.Type != "file" && c.Storage.Type != "sqlite" && c.Storage.Type != "postgresql" {
		return fmt.Errorf("unsupported storage type: %s", c.Storage.Type)
	}

	// TODO: Validate data path
	if c.Storage.DataPath == "" {
		return fmt.Errorf("data path cannot be empty")
	}

	// TODO: Validate log level
	validLogLevels := []string{"debug", "info", "warn", "error"}
	if !contains(validLogLevels, c.App.LogLevel) {
		return fmt.Errorf("invalid log level: %s", c.App.LogLevel)
	}

	// TODO: Validate output format
	validOutputFormats := []string{"table", "json", "yaml"}
	if !contains(validOutputFormats, c.CLI.OutputFormat) {
		return fmt.Errorf("unsupported output format: %s", c.CLI.OutputFormat)
	}

	return nil
}

// GetDataDir returns the application data directory
// TODO: Create directory if it doesn't exist
// TODO: Set proper permissions
// TODO: Handle permission errors
func (c *Config) GetDataDir() string {
	return c.App.DataDir
}

// GetStoragePath returns the full path to storage file
// TODO: Handle relative vs absolute paths
// TODO: Create parent directories
func (c *Config) GetStoragePath() string {
	// TODO: If absolute path, return as is
	if filepath.IsAbs(c.Storage.DataPath) {
		return c.Storage.DataPath
	}

	// TODO: If relative path, prepend data directory
	return filepath.Join(c.App.DataDir, c.Storage.DataPath)
}

// Helper functions (planned):
// TODO: func getDefaultDataPath() string
// TODO: func getDefaultDataDir() string
// TODO: func getDefaultCacheDir() string
// TODO: func contains(slice []string, item string) bool
// TODO: func getEnv(key, defaultValue string) string
// TODO: func getEnvInt(key string, defaultValue int) int
// TODO: func getEnvBool(key string, defaultValue bool) bool

// getDefaultDataPath returns the default data file path
func getDefaultDataPath() string {
	home, err := os.UserHomeDir()
	if err != nil {
		return "todos.db" // fallback
	}
	return filepath.Join(home, "todoapp", "todos.db")
}

// getDefaultDataDir returns the default application data directory
func getDefaultDataDir() string {
	home, err := os.UserHomeDir()
	if err != nil {
		return "./data" // fallback
	}
	return filepath.Join(home, "todoapp")
}

// getDefaultCacheDir returns the default cache directory
func getDefaultCacheDir() string {
	home, err := os.UserHomeDir()
	if err != nil {
		return "./cache" // fallback
	}
	return filepath.Join(home, ".cache", "todoapp")
}

// contains checks if a slice contains a specific item
func contains(slice []string, item string) bool {
	for _, s := range slice {
		if s == item {
			return true
		}
	}
	return false
}

// getEnv gets environment variable with default value
func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

// getEnvInt gets integer environment variable with default value
func getEnvInt(key string, defaultValue int) int {
	if value := os.Getenv(key); value != "" {
		if intValue, err := strconv.Atoi(value); err == nil {
			return intValue
		}
	}
	return defaultValue
}

// getEnvBool gets boolean environment variable with default value
func getEnvBool(key string, defaultValue bool) bool {
	if value := os.Getenv(key); value != "" {
		lowerValue := strings.ToLower(value)
		switch lowerValue {
		case "true", "1", "yes", "y":
			return true
		case "false", "0", "no", "n":
			return false
		}
	}
	return defaultValue
}

// mergeConfig merges configuration from file into existing config
func mergeConfig(base, override *Config) {
	if override.Storage.Type != "" {
		base.Storage.Type = override.Storage.Type
	}
	if override.Storage.DataPath != "" {
		base.Storage.DataPath = override.Storage.DataPath
	}
	if override.Storage.FileMode != 0 {
		base.Storage.FileMode = override.Storage.FileMode
	}

	if override.App.Name != "" {
		base.App.Name = override.App.Name
	}
	if override.App.Version != "" {
		base.App.Version = override.App.Version
	}
	if override.App.Description != "" {
		base.App.Description = override.App.Description
	}
	if override.App.LogLevel != "" {
		base.App.LogLevel = override.App.LogLevel
	}
	if override.App.DataDir != "" {
		base.App.DataDir = override.App.DataDir
	}
	if override.App.CacheDir != "" {
		base.App.CacheDir = override.App.CacheDir
	}
	if override.App.MaxBackups != 0 {
		base.App.MaxBackups = override.App.MaxBackups
	}

	if override.CLI.OutputFormat != "" {
		base.CLI.OutputFormat = override.CLI.OutputFormat
	}
	if override.CLI.Pagination != 0 {
		base.CLI.Pagination = override.CLI.Pagination
	}
	if override.CLI.ColorOutput {
		base.CLI.ColorOutput = override.CLI.ColorOutput
	}
}

// normalizeConfig normalizes configuration paths and values
func normalizeConfig(cfg *Config) {
	// Expand tilde and environment variables in paths
	cfg.Storage.DataPath = expandPath(cfg.Storage.DataPath)
	cfg.App.DataDir = expandPath(cfg.App.DataDir)
	cfg.App.CacheDir = expandPath(cfg.App.CacheDir)
}

// expandPath expands environment variables and ~ in paths
func expandPath(path string) string {
	// First expand environment variables like $HOME, $USER
	expanded := os.ExpandEnv(path)

	// Then expand tilde ~ to home directory
	if strings.HasPrefix(expanded, "~") {
		home, err := os.UserHomeDir()
		if err != nil {
			return expanded // return as-is if home not found
		}
		return filepath.Join(home, strings.TrimPrefix(expanded, "~"))
	}

	// For relative paths, resolve them against the project root if found.
	if !filepath.IsAbs(expanded) {
		if projectRoot != "" {
			return filepath.Join(projectRoot, expanded)
		}
		// Fallback to making it absolute based on the current working directory.
		if abs, err := filepath.Abs(expanded); err == nil {
			return abs
		}
	}

	return filepath.Clean(expanded)
}

// expandTilde expands ~ to home directory
func expandTilde(path string) string {
	if strings.HasPrefix(path, "~") {
		home, err := os.UserHomeDir()
		if err != nil {
			return path // return as-is if home not found
		}
		return filepath.Join(home, strings.TrimPrefix(path, "~"))
	}
	return path
}

// overrideWithEnv overrides configuration with environment variables
func overrideWithEnv(cfg *Config) {
	// Storage configuration
	if envType := getEnv("TODOAPP_STORAGE_TYPE", ""); envType != "" {
		cfg.Storage.Type = envType
	}
	if envPath := getEnv("TODOAPP_STORAGE_DATA_PATH", ""); envPath != "" {
		cfg.Storage.DataPath = envPath
	}
	if envMode := getEnvInt("TODOAPP_STORAGE_FILE_MODE", 0); envMode != 0 {
		cfg.Storage.FileMode = envMode
	}

	// App configuration
	if envName := getEnv("TODOAPP_APP_NAME", ""); envName != "" {
		cfg.App.Name = envName
	}
	if envVersion := getEnv("TODOAPP_APP_VERSION", ""); envVersion != "" {
		cfg.App.Version = envVersion
	}
	if envDescription := getEnv("TODOAPP_APP_DESCRIPTION", ""); envDescription != "" {
		cfg.App.Description = envDescription
	}
	if envLogLevel := getEnv("TODOAPP_APP_LOG_LEVEL", ""); envLogLevel != "" {
		cfg.App.LogLevel = envLogLevel
	}
	if envDataDir := getEnv("TODOAPP_APP_DATA_DIR", ""); envDataDir != "" {
		cfg.App.DataDir = envDataDir
	}
	if envCacheDir := getEnv("TODOAPP_APP_CACHE_DIR", ""); envCacheDir != "" {
		cfg.App.CacheDir = envCacheDir
	}
	if envMaxBackups := getEnvInt("TODOAPP_APP_MAX_BACKUPS", 0); envMaxBackups != 0 {
		cfg.App.MaxBackups = envMaxBackups
	}

	// CLI configuration
	if envFormat := getEnv("TODOAPP_CLI_OUTPUT_FORMAT", ""); envFormat != "" {
		cfg.CLI.OutputFormat = envFormat
	}
	if envPagination := getEnvInt("TODOAPP_CLI_PAGINATION", 0); envPagination != 0 {
		cfg.CLI.Pagination = envPagination
	}
	if envColorValue := os.Getenv("TODOAPP_CLI_COLOR_OUTPUT"); envColorValue != "" {
		if colorBool, err := strconv.ParseBool(envColorValue); err == nil {
			cfg.CLI.ColorOutput = colorBool
		}
	}
}
