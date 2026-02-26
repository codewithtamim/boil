package cmd

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/codewithtamim/boil/internal/generator"
	"github.com/codewithtamim/boil/internal/tui"
)

const Version = "0.3.0"

func Execute() error {
	args := os.Args[1:]

	// boil / boil init → interactive
	if len(args) == 0 {
		return tui.Run(tui.Options{Version: Version})
	}

	cmd := args[0]
	rest := args[1:]

	// Aliases for init
	if cmd == "i" || cmd == "create" {
		cmd = "init"
	}

	switch cmd {
	case "init", "new":
		return runInit(rest)
	case "version", "-v", "--version":
		fmt.Println("boil", Version)
		return nil
	case "help", "-h", "--help":
		printUsage()
		return nil
	default:
		return fmt.Errorf("unknown command: %s\nRun 'boil help' for usage", cmd)
	}
}

func runInit(args []string) error {
	var projectName string
	yes := false

	for _, a := range args {
		if a == "-y" || a == "--yes" {
			yes = true
			continue
		}
		if a != "" && a != "-" && projectName == "" {
			projectName = a
		}
	}

	// boil init -y [name] or boil init <name> -y → non-interactive (like npm init -y)
	if yes {
		if projectName == "" || projectName == "." {
			cwd, err := os.Getwd()
			if err != nil {
				return fmt.Errorf("get cwd: %w", err)
			}
			projectName = filepath.Base(cwd)
		}
		cfg := generator.DefaultConfig(projectName)
		cwd, _ := os.Getwd()
		if err := generator.Generate(cfg, cwd); err != nil {
			return fmt.Errorf("generate: %w", err)
		}
		fmt.Printf("Done.\n\n  %s/%s\n\n", cwd, projectName)
		return nil
	}

	// boil init or boil init <name> → interactive (like npm init / npm create vite my-app)
	initName := projectName
	if initName == "." {
		initName = "" // TUI will use cwd base
	}
	return tui.Run(tui.Options{
		InitialProjectName: initName,
		Version:            Version,
	})
}

func printUsage() {
	fmt.Println(`boil — Go project scaffolding (clean architecture)

Usage:
  boil                  Start interactive setup (like npm init)
  boil init             Start interactive setup
  boil init <name>      Interactive setup with project name pre-filled
  boil init <name> -y   Create project with defaults, no prompts (like npm init -y)
  boil init -y          Create in current directory with defaults

Examples:
  boil                  # Interactive, asks for everything
  boil init my-api      # Interactive, "my-api" pre-filled for project name
  boil init my-api -y   # Quick create with defaults

  boil version          Show version
  boil help             Show this help`)
}
