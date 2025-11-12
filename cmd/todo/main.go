// main.go - Main CLI entry point for Todo application
package main

import (
	// Standard library imports
	"flag"
	"fmt"
	"log"
	"os"
	"time"

	// Internal package imports
	"todoapp/internal/config"
	"todoapp/internal/storage"
	"todoapp/internal/todo"
)

// Version information (set at build time with ldflags)
var (
	Version   = "dev"
	Commit    = "unknown"
	BuildTime = "unknown"
)

// Global configuration
var appConfig *config.Config

func main() {
	// Parse command line flags
	configPath := flag.String("config", "", "Path to config file")
	showVersion := flag.Bool("version", false, "Show version information")
	verbose := flag.Bool("verbose", false, "Enable verbose logging")
	flag.Parse()

	// Show version and exit
	if *showVersion {
		fmt.Printf("Todo App %s (build: %s, commit: %s)\n", Version, BuildTime, Commit)
		os.Exit(0)
	}

	// Initialize configuration
	if err := initializeConfig(*configPath); err != nil {
		log.Fatalf("Failed to initialize configuration: %v", err)
	}

	// Override log level if verbose flag is set
	if *verbose {
		appConfig.App.LogLevel = "debug"
	}

	// Print configuration status (for debugging)
	printConfigStatus(*configPath)

	// Initialize storage
	storageInstance := storage.NewFileStorage(appConfig.Storage.DataPath)
	if err := storageInstance.Initialize(); err != nil {
		log.Fatalf("Failed to initialize storage: %v", err)
	}

	// Initialize todo service
	todoService := todo.NewService(storageInstance)

	// Execute CLI commands
	if err := executeCLI(todoService); err != nil {
		log.Fatalf("Command execution failed: %v", err)
	}
}

// initializeConfig loads and validates application configuration
func initializeConfig(configPath string) error {
	var err error
	appConfig, err = config.LoadConfig(configPath)
	if err != nil {
		return err
	}
	return nil
}

// printConfigStatus prints configuration loading status for debugging
func printConfigStatus(customPath string) {
	fmt.Printf("Configuration loaded successfully\n")
	fmt.Printf("  App Name: %s\n", appConfig.App.Name)
	fmt.Printf("  Version: %s\n", appConfig.App.Version)
	fmt.Printf("  Log Level: %s\n", appConfig.App.LogLevel)
	fmt.Printf("  Data Directory: %s\n", appConfig.App.DataDir)
	fmt.Printf("  Storage Type: %s\n", appConfig.Storage.Type)
	fmt.Printf("  Storage Path: %s\n", appConfig.Storage.DataPath)

	if customPath != "" {
		fmt.Printf("  Custom Config: %s\n", customPath)
	} else {
		fmt.Printf("  Config Source: Default locations\n")
	}
	fmt.Println()
}

// executeCLI handles command line interface execution
func executeCLI(todoService *todo.Service) error {
	// Get command line arguments after flags
	args := flag.Args()

	// If no arguments provided, show help
	if len(args) == 0 {
		return showHelp()
	}

	command := args[0]
	switch command {
	case "init":
		return cmdInit(todoService)
	case "add":
		if len(args) < 2 {
			return fmt.Errorf("add command requires a todo text argument")
		}
		return cmdAdd(todoService, args[1:])
	case "list":
		return cmdList(todoService)
	case "complete":
		if len(args) < 2 {
			return fmt.Errorf("complete command requires a todo ID argument")
		}
		return cmdComplete(todoService, args[1])
	case "delete":
		if len(args) < 2 {
			return fmt.Errorf("delete command requires a todo ID argument")
		}
		return cmdDelete(todoService, args[1])
	case "help":
		return showHelp()
	case "version":
		fmt.Printf("Todo App %s (build: %s, commit: %s)\n", Version, BuildTime, Commit)
		return nil
	default:
		return fmt.Errorf("unknown command: %s. Use 'help' for available commands.", command)
	}
}

// cmdInit initializes the application storage
func cmdInit(todoService *todo.Service) error {
	fmt.Println("Initializing Todo App...")
	if err := config.CreateDefaultConfigFile(); err != nil {
		return fmt.Errorf("failed to create default config file: %w", err)
	}
	fmt.Printf("Data directory: %s\n", appConfig.App.DataDir)
	fmt.Printf("Storage file: %s\n", appConfig.GetStoragePath())
	fmt.Println("Initialization complete!")
	return nil
}

// cmdAdd adds a new todo item
func cmdAdd(todoService *todo.Service, args []string) error {
	if len(args) == 0 {
		return fmt.Errorf("no todo text provided")
	}

	text := ""
	for i, arg := range args {
		if i > 0 {
			text += " "
		}
		text += arg
	}

	// Create a basic todo for now (placeholder implementation)
	todo := struct {
		ID        int
		Text      string
		Completed bool
		CreatedAt time.Time
		Priority  int
	}{
		ID:        1,
		Text:      text,
		Completed: false,
		CreatedAt: time.Now(),
		Priority:  2,
	}

	fmt.Printf("Added todo: %s (ID: %d)\n", todo.Text, todo.ID)
	return nil
}

// cmdList lists all todo items
func cmdList(todoService *todo.Service) error {
	fmt.Println("Todo List:")
	fmt.Println("ID | Text                | Status    | Created")
	fmt.Println("----|--------------------|-----------|------------------")

	// For now, show empty list
	fmt.Println("No todos found. Use 'add' to create one.")
	return nil
}

// cmdComplete marks a todo as complete
func cmdComplete(todoService *todo.Service, idStr string) error {
	// Placeholder implementation
	fmt.Printf("Marking todo %s as complete...\n", idStr)
	return nil
}

// cmdDelete deletes a todo
func cmdDelete(todoService *todo.Service, idStr string) error {
	// Placeholder implementation
	fmt.Printf("Deleting todo %s...\n", idStr)
	return nil
}

// showHelp displays help information
func showHelp() error {
	fmt.Println("Todo App - A simple CLI todo manager")
	fmt.Println()
	fmt.Printf("Version: %s (build: %s, commit: %s)\n", Version, BuildTime, Commit)
	fmt.Println()
	fmt.Println("Usage: todo [options] <command> [arguments]")
	fmt.Println()
	fmt.Println("Commands:")
	fmt.Println("  init                         Initialize application")
	fmt.Println("  add <text>                   Add a new todo item")
	fmt.Println("  list                         List all todos")
	fmt.Println("  complete <id>                Mark todo as complete")
	fmt.Println("  delete <id>                  Delete a todo")
	fmt.Println("  help                         Show this help")
	fmt.Println("  version                      Show version information")
	fmt.Println()
	fmt.Println("Options:")
	fmt.Println("  -config <path>              Path to config file")
	fmt.Println("  -version                    Show version information")
	fmt.Println("  -verbose                    Enable verbose logging")
	fmt.Println()
	fmt.Println("Configuration:")
	fmt.Printf("  Config will be loaded from: %s\n", getConfigSearchPath())
	fmt.Printf("  Data directory: %s\n", appConfig.App.DataDir)
	fmt.Printf("  Log level: %s\n", appConfig.App.LogLevel)
	return nil
}

// getConfigSearchPath returns information about config file search paths
func getConfigSearchPath() string {
	return "Current directory (~/.todoapp/config.yaml) or /etc/todoapp/config.yaml"
}
