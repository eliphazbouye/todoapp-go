// config.go - Configuration management
package config

import (
	// Standard library imports
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"gopkg.in/yaml.v3"
	// External imports
)

// Config represents the application configuration
type Config struct {
	// Data storage configuration
	// TODO: Support multiple storage backends
	Storage struct {
		// File-based storage settings
		// TODO: Support environment variable overrides
		// TODO: Support config file overrides
		Type     string // "file", "sqlite", "postgresql"
		DataPath string // Path to data file
		FileMode int    // File permissions
	} `yaml:"storage"`

	// Application settings
	App struct {
		// Application metadata
		// TODO: Load from build-time variables
		Name        string // App name
		Version     string // App version
		Description string // App description

		// Runtime settings
		// TODO: Support different log levels
		// TODO: Support custom log format
		LogLevel   string // "debug", "info", "warn", "error"
		DataDir    string // Application data directory
		CacheDir   string // Cache directory
		MaxBackups int    // Maximum backup files
	} `yaml:"app"`

	// CLI settings
	CLI struct {
		// TODO: Support custom command aliases
		// TODO: Support custom output formats
		// TODO: Support custom pagination
		OutputFormat string // "table", "json", "yaml"
		Pagination   int    // Items per page
		ColorOutput  bool   // Enable colored output
	} `yaml:"cli"`
}

// DefaultConfig returns a configuration with default values
// TODO: Load defaults from environment
// TODO: Support profile-based configurations
// TODO: Validate configuration on creation
func DefaultConfig() *Config {
	// TODO: Get user home directory
	// TODO: Resolve ~ in paths
	// TODO: Set platform-specific defaults

	cfg := &Config{}

	// Default storage configuration
	cfg.Storage.Type = "sqlite"
	cfg.Storage.DataPath = getDefaultDataPath()
	cfg.Storage.FileMode = 0644

	// Default application configuration
	cfg.App.Name = "todoapp"
	cfg.App.Version = "dev"
	cfg.App.Description = "A simple todo CLI application"
	cfg.App.LogLevel = "info"
	cfg.App.DataDir = getDefaultDataDir()
	cfg.App.CacheDir = getDefaultCacheDir()
	cfg.App.MaxBackups = 5

	// Default CLI configuration
	cfg.CLI.OutputFormat = "table"
	cfg.CLI.Pagination = 50
	cfg.CLI.ColorOutput = true

	// TODO: Load from environment variables
	// TODO: Load from config file
	// TODO: Override with command line flags

	return cfg
}

// LoadConfig loads configuration from multiple sources
func LoadConfig() (*Config, error) {
	// Step 1: Start with defaults
	cfg := DefaultConfig()

	// Step 2: Load from config file
	configFile, err := findConfigFile("")
	if err == nil {
		fileCfg, err := loadYAMLConfig(configFile)
		if err != nil {
			return nil, fmt.Errorf("failed to load config file: %w", err)
		}
		mergeConfig(cfg, fileCfg)
	}

	// Step 3: Normalize and validate
	normalizeConfig(cfg)

	return cfg, cfg.Validate()
}

// findConfigFile searches for config file in standard locations
func findConfigFile(customPath string) (string, error) {
	// Priority 1: Custom path from flag
	if customPath != "" {
		if absPath, err := filepath.Abs(customPath); err == nil {
			if fileExists(absPath) {
				fmt.Printf("DEBUG: Found config file at custom path: %s\n", absPath)
				return absPath, nil
			}
		}
	}

	// Priority 2-5: Standard locations
	locations := []string{
		"./config.yaml",
		"./config.yml",
		"~/.todoapp/config.yaml",
		"~/.todoapp/config.yml",
		"/etc/todoapp/config.yaml",
		"/etc/todoapp/config.yml",
	}

	for _, location := range locations {
		expandedPath := expandTilde(location)
		fmt.Printf("DEBUG: Checking config path: %s -> %s\n", location, expandedPath)
		if fileExists(expandedPath) {
			fmt.Printf("DEBUG: Found config file at: %s\n", expandedPath)
			return expandedPath, nil
		} else {
			fmt.Printf("DEBUG: File does not exist: %s\n", expandedPath)
		}
	}

	return "", fmt.Errorf("no config file found")
}

// loadYAMLConfig loads and parses YAML config file
func loadYAMLConfig(filename string) (*Config, error) {
	data, err := os.ReadFile(filename)
	if err != nil {
		return nil, fmt.Errorf("failed to read config file: %w", err)
	}

	fmt.Printf("DEBUG: YAML content:\n%s\n", string(data))

	var cfg Config
	if err := yaml.Unmarshal(data, &cfg); err != nil {
		return nil, fmt.Errorf("failed to parse YAML config: %w", err)
	}

	fmt.Printf("DEBUG: Parsed config - Type: %s, DataPath: %s, LogLevel: %s\n",
		cfg.Storage.Type, cfg.Storage.DataPath, cfg.App.LogLevel)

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

// expandPath expands ~ and environment variables in a path
// TODO: Expand ~ to home directory
// TODO: Expand environment variables like $HOME
// TODO: Handle Windows environment variables
func expandPath(path string) string {
	// TODO: Expand ~ to home directory
	// TODO: Expand environment variables
	// TODO: Return expanded path
	return path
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
	// Normalize paths
	cfg.Storage.DataPath = expandTilde(cfg.Storage.DataPath)
	cfg.App.DataDir = expandTilde(cfg.App.DataDir)
	cfg.App.CacheDir = expandTilde(cfg.App.CacheDir)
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
