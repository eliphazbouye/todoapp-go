# Config File Loading System Plan

## Overview
This document outlines the implementation plan for a robust configuration file loading system in the Go Todo CLI application.

## 1. Config File Discovery Architecture

### 1.1 Search Order
Configuration files are searched in the following priority order:

```
1. Command Line Flag (--config)
2. Current Directory
   ├── ./config.yaml
   ├── ./config.json
   ├── ./config.toml
3. User Home Directory
   ├── ~/.todoapp/config.yaml
   ├── ~/.todoapp/config.json
   ├── ~/.todoapp/config.toml
4. System Directory
   ├── /etc/todoapp/config.yaml
   ├── /etc/todoapp/config.json
   ├── /etc/todoapp/config.toml
5. Application Data Directory
   ├── ~/.todoapp/config.yaml
```

### 1.2 Search Implementation
```go
// findConfigFile searches for config file in standard locations
func findConfigFile(customPath string) (string, error) {
    // Priority 1: Custom path from flag
    if customPath != "" {
        if absPath, err := filepath.Abs(customPath); err == nil {
            if fileExists(absPath) {
                return absPath, nil
            }
        }
    }
    
    // Priority 2-5: Standard locations
    locations := []string{
        "./config.yaml",
        "~/.todoapp/config.yaml",,
        "/etc/todoapp/config.yaml",
    }
    
    for _, location := range locations {
        expandedPath := expandTilde(location)
        if fileExists(expandedPath) {
            return expandedPath, nil
        }
    }
    
    return "", fmt.Errorf("no config file found")
}
```

## 2. Format Support

### 2.1 Supported Format
- **YAML** (.yaml, .yml) - Human-readable, default choice

### 2.2 Format Detection
```go
// detectFormat determines config file format from extension
func detectFormat(filename string) string {
    ext := strings.ToLower(filepath.Ext(filename))
    switch ext {
    case ".yaml", ".yml":
        return "yaml"
    default:
        return "yaml" // default fallback
    }
}
```

### 2.3 Unified Loading Interface
```go
// loadConfigFile loads and parses config file based on format
func loadConfigFile(filename string) (*Config, error) {
    format := detectFormat(filename)
    
    switch format {
    case "yaml":
        return loadYAMLConfig(filename)
    default:
        return nil, fmt.Errorf("unsupported config format: %s", format)
    }
}
```

## 3. Configuration Priority System

### 3.1 Priority Hierarchy
```
1. Build-time Defaults (Lowest Priority)
2. Configuration File
3. Environment Variables
4. Command Line Flags (Highest Priority)
```

### 3.2 Implementation Strategy
```go
func LoadConfig() (*Config, error) {
    // Step 1: Start with defaults
    cfg := DefaultConfig()
    
    // Step 2: Load from config file (if exists)
    if configFile, err := findConfigFile(""); err == nil {
        fileCfg, err := loadConfigFile(configFile)
        if err != nil {
            return nil, fmt.Errorf("failed to load config file: %w", err)
        }
        mergeConfig(cfg, fileCfg)
    }
    
    // Step 3: Override with environment variables
    overrideWithEnv(cfg)
    
    // Step 4: Override with command line flags
    overrideWithFlags(cfg)
    
    // Step 5: Normalize and validate
    normalizeConfig(cfg)
    
    return cfg, cfg.Validate()
}
```

## 4. Environment Variable Integration

### 4.1 Environment Variable Mapping
```yaml
# Environment Variable to Config Mapping
TODOAPP_STORAGE_TYPE → cfg.Storage.Type
TODOAPP_STORAGE_DATA_PATH → cfg.Storage.DataPath
TODOAPP_STORAGE_FILE_MODE → cfg.Storage.FileMode
TODOAPP_APP_NAME → cfg.App.Name
TODOAPP_APP_VERSION → cfg.App.Version
TODOAPP_APP_LOG_LEVEL → cfg.App.LogLevel
TODOAPP_APP_DATA_DIR → cfg.App.DataDir
TODOAPP_APP_CACHE_DIR → cfg.App.CacheDir
TODOAPP_APP_MAX_BACKUPS → cfg.App.MaxBackups
TODOAPP_CLI_OUTPUT_FORMAT → cfg.CLI.OutputFormat
TODOAPP_CLI_PAGINATION → cfg.CLI.Pagination
TODOAPP_CLI_COLOR_OUTPUT → cfg.CLI.ColorOutput
```

### 4.2 Environment Variable Parser
```go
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
    if envLogLevel := getEnv("TODOAPP_APP_LOG_LEVEL", ""); envLogLevel != "" {
        cfg.App.LogLevel = envLogLevel
    }
    
    // CLI configuration
    if envFormat := getEnv("TODOAPP_CLI_OUTPUT_FORMAT", ""); envFormat != "" {
        cfg.CLI.OutputFormat = envFormat
    }
    if envPagination := getEnvInt("TODOAPP_CLI_PAGINATION", 0); envPagination != 0 {
        cfg.CLI.Pagination = envPagination
    }
    if envColor := getEnvBool("TODOAPP_CLI_COLOR_OUTPUT", cfg.CLI.ColorOutput) {
        cfg.CLI.ColorOutput = envColor
    }
}
```

## 5. Path Resolution and Normalization

### 5.1 Path Expansion
```go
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

func expandEnvVars(path string) string {
    return os.ExpandEnv(path)
}

func normalizePath(path string) string {
    // Expand environment variables
    expanded := expandEnvVars(path)
    
    // Expand tilde
    expanded = expandTilde(expanded)
    
    // Make absolute
    if !filepath.IsAbs(expanded) {
        abs, _ := filepath.Abs(expanded)
        expanded = abs
    }
    
    // Clean path
    return filepath.Clean(expanded)
}
```

### 5.2 Directory Creation
```go
func ensureConfigDirectories(cfg *Config) error {
    dirs := []string{
        cfg.App.DataDir,
        cfg.App.CacheDir,
        filepath.Dir(cfg.Storage.DataPath),
    }
    
    for _, dir := range dirs {
        normalized := normalizePath(dir)
        if err := os.MkdirAll(normalized, 0755); err != nil {
            return fmt.Errorf("failed to create directory %s: %w", dir, err)
        }
    }
    
    return nil
}
```

## 6. Configuration Structure and Example Files

### 6.1 YAML Config Example
```yaml
# ~/.todoapp/config.yaml
storage:
  type: "sqlite"
  data_path: "~/todoapp/todos.db"
  file_mode: 0644

app:
  name: "todoapp"
  version: "1.0.0"
  description: "A simple todo CLI application"
  log_level: "info"
  data_dir: "~/.todoapp"
  cache_dir: "~/.cache/todoapp"
  max_backups: 5

cli:
  output_format: "table"
  pagination: 50
  color_output: true
```

## 7. Error Handling and Validation

### 7.1 Configuration Validation
```go
func (c *Config) Validate() error {
    var errors []string
    
    // Validate storage configuration
    validStorageTypes := []string{"file", "sqlite", "postgresql"}
    if !contains(validStorageTypes, c.Storage.Type) {
        errors = append(errors, fmt.Sprintf("unsupported storage type: %s", c.Storage.Type))
    }
    
    if c.Storage.DataPath == "" {
        errors = append(errors, "data path cannot be empty")
    } else {
        // Check if path is valid
        normalizedPath := normalizePath(c.Storage.DataPath)
        if dir := filepath.Dir(normalizedPath); !dirExists(dir) {
            errors = append(errors, fmt.Sprintf("data directory does not exist: %s", dir))
        }
    }
    
    // Validate app configuration
    validLogLevels := []string{"debug", "info", "warn", "error"}
    if !contains(validLogLevels, c.App.LogLevel) {
        errors = append(errors, fmt.Sprintf("invalid log level: %s", c.App.LogLevel))
    }
    
    // Validate CLI configuration
    validOutputFormats := []string{"table", "json", "yaml"}
    if !contains(validOutputFormats, c.CLI.OutputFormat) {
        errors = append(errors, fmt.Sprintf("unsupported output format: %s", c.CLI.OutputFormat))
    }
    
    if c.CLI.Pagination < 1 || c.CLI.Pagination > 1000 {
        errors = append(errors, fmt.Sprintf("pagination must be between 1 and 1000: %d", c.CLI.Pagination))
    }
    
    if len(errors) > 0 {
        return fmt.Errorf("configuration validation failed:\n%s", strings.Join(errors, "\n"))
    }
    
    return nil
}
```

### 7.2 Error Recovery Strategies
```go
// Robust loading with fallback
func LoadConfigWithFallback() (*Config, error) {
    cfg, err := LoadConfig()
    if err != nil {
        // Try to load with minimal configuration
        cfg = DefaultConfig()
        cfg.App.LogLevel = "error" // Minimal logging
        
        if configErr := cfg.Validate(); configErr != nil {
            return nil, fmt.Errorf("failed to load any valid configuration: %w", configErr)
        }
        
        fmt.Fprintf(os.Stderr, "Warning: Using minimal configuration due to error: %v\n", err)
    }
    
    return cfg, nil
}
```

## 8. Testing Strategy

### 8.1 Test Cases
1. **Config File Discovery**
   - Test each standard location
   - Test file format detection
   - Test custom path override

2. **Configuration Merging**
   - Test each priority level
   - Test partial config file override
   - Test environment variable override

3. **Path Resolution**
   - Test tilde expansion on different OS
   - Test environment variable expansion
   - Test relative to absolute path conversion

4. **Error Scenarios**
   - Test invalid config files
   - Test missing directories
   - Test permission errors

### 8.2 Test Implementation Examples
```go
// Example test for config file loading
func TestLoadConfigFile(t *testing.T) {
    // Create temporary config file
    tmpDir := t.TempDir()
    configFile := filepath.Join(tmpDir, "config.yaml")
    
    yamlContent := `
storage:
  type: sqlite
  data_path: test.db
app:
  log_level: debug
`
    
    if err := os.WriteFile(configFile, []byte(yamlContent), 0644); err != nil {
        t.Fatal(err)
    }
    
    // Test loading
    cfg, err := loadConfigFile(configFile)
    assert.NoError(t, err)
    assert.Equal(t, "sqlite", cfg.Storage.Type)
    assert.Equal(t, "test.db", cfg.Storage.DataPath)
    assert.Equal(t, "debug", cfg.App.LogLevel)
}
```

## 9. Implementation Timeline

### Phase 1: Core Infrastructure
- [ ] Implement config file discovery
- [ ] Add basic YAML parsing
- [ ] Create configuration structure

### Phase 2: Advanced Features
- [ ] Implement environment variable integration
- [ ] Add path resolution and normalization

### Phase 3: Validation and Error Handling
- [ ] Implement comprehensive validation
- [ ] Add error recovery strategies
- [ ] Create testing framework

### Phase 4: Testing and Polish
- [ ] Comprehensive test coverage
- [ ] Performance optimization
- [ ] Documentation and examples

## 10. Dependencies

### Required Packages
```go
// go.mod additions
require (
    github.com/spf13/viper v1.18.0    // Advanced config management
    gopkg.in/yaml.v3 v3.0.1          // YAML parsing
)
```

### Standard Library Usage
- `os` - Environment variables, file operations
- `path/filepath` - Path manipulation
- `io/ioutil` - File reading (deprecated in Go 1.16+)
- `encoding/json` - JSON parsing
- `fmt` - Formatting and error handling