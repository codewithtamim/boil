package tui

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/charmbracelet/huh"
	"github.com/charmbracelet/huh/spinner"
	"github.com/charmbracelet/lipgloss"
	"github.com/codewithtamim/boil/internal/generator"
	"github.com/codewithtamim/boil/internal/pkgsearch"
)

// Options configures the interactive TUI.
type Options struct {
	// InitialProjectName pre-fills the project name (e.g. from `boil init my-api`).
	InitialProjectName string
	// Version is shown in the intro banner (e.g. "create-boil v0.3.0").
	Version string
}

var (
	dimStyle = lipgloss.NewStyle().
		Foreground(lipgloss.Color("240"))

	errorStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("196"))

	successStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("32"))
)

// themeNPM returns a minimal theme similar to npm create / inquirer style.
func themeNPM() *huh.Theme {
	t := huh.ThemeBase()
	cyan := lipgloss.Color("36")
	green := lipgloss.Color("32")
	red := lipgloss.Color("196")

	t.Focused.Title = t.Focused.Title.Foreground(cyan)
	t.Focused.Description = t.Focused.Description.Foreground(lipgloss.Color("240"))
	t.Focused.ErrorIndicator = t.Focused.ErrorIndicator.Foreground(red)
	t.Focused.ErrorMessage = t.Focused.ErrorMessage.Foreground(red)
	t.Focused.SelectSelector = t.Focused.SelectSelector.Foreground(cyan).SetString("> ")
	t.Focused.MultiSelectSelector = t.Focused.MultiSelectSelector.Foreground(cyan).SetString("> ")
	t.Focused.SelectedPrefix = t.Focused.SelectedPrefix.Foreground(green).SetString("◉ ")
	t.Focused.UnselectedPrefix = t.Focused.UnselectedPrefix.Foreground(lipgloss.Color("240")).SetString("○ ")
	t.Focused.TextInput.Prompt = t.Focused.TextInput.Prompt.Foreground(cyan).SetString("? ")
	t.Focused.TextInput.Placeholder = t.Focused.TextInput.Placeholder.Foreground(lipgloss.Color("240"))
	t.Blurred = t.Focused
	t.Blurred.Base = t.Focused.Base.BorderStyle(lipgloss.HiddenBorder())
	t.Blurred.NextIndicator = lipgloss.NewStyle()
	t.Blurred.PrevIndicator = lipgloss.NewStyle()
	return t
}

// runPrompt runs a single-field form (used for package search which is dynamic).
func runPrompt(f huh.Field, theme *huh.Theme) error {
	return huh.NewForm(huh.NewGroup(f)).WithTheme(theme).Run()
}

// Run starts the interactive TUI and generates a project on completion.
func Run(opts Options) error {
	var (
		projectName  string
		moduleName   string
		webFramework string
		database     string
		starter      string   // "none" | "sample"
		addOns       []string // "docker", "makefile", "air"
		proceed      bool
	)

	theme := themeNPM()

	// Default project name: from CLI arg, or current directory name (npm-style)
	defaultName := strings.TrimSpace(opts.InitialProjectName)
	if defaultName == "" || defaultName == "." {
		if cwd, err := os.Getwd(); err == nil {
			defaultName = filepath.Base(cwd)
		}
	}
	if defaultName == "" || defaultName == "." {
		defaultName = "my-api"
	}
	defaultModule := "github.com/user/" + defaultName

	// Intro (npm create style)
	fmt.Println()
	version := opts.Version
	if version == "" {
		version = "0.3.0"
	}
	fmt.Println(dimStyle.Render("create-boil") + " " + dimStyle.Render("v"+version))
	fmt.Println()
	fmt.Println(dimStyle.Render("Scaffolding a Go project in the current directory."))
	fmt.Println(dimStyle.Render("Press Tab to move, Shift+Tab to go back."))
	fmt.Println()

	// Single form with groups for back-navigation
	form := huh.NewForm(
		// Group 1: Project name + Module path
		huh.NewGroup(
			huh.NewInput().
				Title("Project name").
				Placeholder(defaultName).
				Value(&projectName),
			huh.NewInput().
				Title("Module path").
				Description("Go module path (e.g. github.com/user/repo). Replace 'user' with your GitHub username or org.").
				Placeholder(defaultModule).
				Value(&moduleName),
		),
		// Group 2: Web framework + Database
		huh.NewGroup(
			huh.NewSelect[string]().
				Title("Web framework").
				Options(
					huh.NewOption("Fiber", "fiber"),
					huh.NewOption("Echo", "echo"),
					huh.NewOption("Gin", "gin"),
					huh.NewOption("Chi", "chi"),
					huh.NewOption("net/http", "nethttp"),
				).
				Value(&webFramework),
			huh.NewSelect[string]().
				Title("Database").
				Options(
					huh.NewOption("None", "none"),
					huh.NewOption("MySQL + GORM", "mysql-gorm"),
					huh.NewOption("PostgreSQL + GORM", "postgres-gorm"),
					huh.NewOption("MySQL + sqlx", "mysql-sqlx"),
					huh.NewOption("PostgreSQL + sqlx", "postgres-sqlx"),
				).
				Value(&database),
		),
		// Group 3: Starter (what you're building)
		huh.NewGroup(
			huh.NewSelect[string]().
				Title("Starter code").
				Description("Sample app includes health handler and env config. Env config is auto-included with database.").
				Options(
					huh.NewOption("None (skeleton only)", "none"),
					huh.NewOption("Sample app (health handler + env config)", "sample"),
				).
				Value(&starter),
		),
		// Group 4: Add-ons (tooling)
		huh.NewGroup(
			huh.NewMultiSelect[string]().
				Title("Add-ons").
				Description("Space to select, Enter to continue. Makefile included by default if none selected.").
				Options(
					huh.NewOption("Docker", "docker"),
					huh.NewOption("Makefile", "makefile"),
					huh.NewOption("Air (hot reload)", "air"),
				).
				Value(&addOns),
		),
		// Group 5: Summary + Confirm
		huh.NewGroup(
			huh.NewNote().
				Title("Summary").
				DescriptionFunc(func() string {
					pn := projectName
					if pn == "" {
						pn = defaultName
					}
					mn := strings.TrimSpace(moduleName)
					if mn == "" {
						mn = "github.com/user/" + pn
					}
					starterStr := starter
					if starterStr == "" {
						starterStr = "none"
					}
					addOnsStr := "none"
					if len(addOns) > 0 {
						addOnsStr = strings.Join(addOns, ", ")
					}
					return fmt.Sprintf("Project: %s\nModule: %s\nFramework: %s\nDatabase: %s\nStarter: %s\nAdd-ons: %s",
						pn, mn, webFramework, database, starterStr, addOnsStr)
				}, &addOns).
				Next(true),
			huh.NewConfirm().
				Title("Proceed with scaffolding?").
				Affirmative("Yes").
				Negative("No").
				Value(&proceed),
		),
	).WithTheme(theme)

	if err := form.Run(); err != nil {
		return fmt.Errorf("form: %w", err)
	}

	if !proceed {
		fmt.Println()
		fmt.Println(dimStyle.Render("Cancelled."))
		return nil
	}

	// Normalize values
	projectName = strings.TrimSpace(projectName)
	if projectName == "" {
		projectName = defaultName
	}
	moduleName = strings.TrimSpace(moduleName)
	if moduleName == "" {
		moduleName = "github.com/user/" + projectName
	}

	includeSample := starter == "sample"
	useGodotenv := includeSample || database != "none"
	includeDocker := contains(addOns, "docker")
	includeMake := contains(addOns, "makefile") || len(addOns) == 0
	includeAir := contains(addOns, "air")

	// Package search loop (separate from main form due to dynamic/async behavior)
	extraPackages := runPackageSearchLoop(theme)

	cfg := generator.ProjectConfig{
		ModuleName:      moduleName,
		ProjectName:     projectName,
		WebFramework:    webFramework,
		Database:        database,
		UseGodotenv:     useGodotenv,
		IncludeSample:   includeSample,
		IncludeDocker:   includeDocker,
		IncludeMakefile: includeMake,
		IncludeAir:      includeAir,
		ExtraPackages:   extraPackages,
	}

	outputDir, err := os.Getwd()
	if err != nil {
		return fmt.Errorf("get cwd: %w", err)
	}

	// Scaffold with spinner
	var genErr error
	if err := spinner.New().
		Title("Scaffolding...").
		Action(func() {
			genErr = generator.Generate(cfg, outputDir)
		}).
		Run(); err != nil {
		return fmt.Errorf("spinner: %w", err)
	}
	if genErr != nil {
		return fmt.Errorf("generate: %w", genErr)
	}

	path := filepath.Join(outputDir, projectName)

	// Success + next steps (npm-style)
	fmt.Println()
	fmt.Println(successStyle.Render("Done."))
	fmt.Println()
	fmt.Println(dimStyle.Render("Scaffolded project in"))
	fmt.Printf("  %s\n\n", path)
	fmt.Println(dimStyle.Render("Next steps:"))
	fmt.Printf("  cd %s\n", projectName)
	fmt.Println("  go mod tidy")
	if useGodotenv {
		fmt.Println("  cp .env.example .env")
	}
	if includeAir {
		fmt.Println(dimStyle.Render("  # Hot reload: go install github.com/air-verse/air@latest"))
		fmt.Println("  air")
	} else {
		fmt.Println("  go run ./cmd")
	}
	fmt.Println()

	return nil
}

func contains(s []string, v string) bool {
	for _, x := range s {
		if x == v {
			return true
		}
	}
	return false
}

// runPackageSearchLoop: search → select → add more? (loop). Supports direct path input and retry on error.
func runPackageSearchLoop(theme *huh.Theme) []string {
	var allPackages []string

	for {
		added := runPackageSearchStep(theme)
		if len(added) > 0 {
			allPackages = append(allPackages, added...)
		}

		var addMore bool
		if err := runPrompt(
			huh.NewConfirm().
				Title("Add more packages?").
				Affirmative("Yes").
				Negative("No, done").
				Value(&addMore),
			theme,
		); err != nil {
			break
		}
		if !addMore {
			break
		}
	}

	return allPackages
}

// runPackageSearchStep: one search/add cycle. Returns packages added this round.
func runPackageSearchStep(theme *huh.Theme) []string {
	var input string
	if err := runPrompt(
		huh.NewInput().
			Title("Add packages").
			Description("Search pkg.go.dev (e.g. uuid, jwt) or enter module path directly (e.g. github.com/rs/zerolog). Enter to skip.").
			Placeholder("uuid, jwt, or github.com/rs/zerolog").
			Value(&input),
		theme,
	); err != nil {
		return nil
	}

	input = strings.TrimSpace(input)
	if input == "" {
		return nil
	}

	// Check if it looks like a direct module path (contains . and /)
	if strings.Contains(input, ".") && strings.Contains(input, "/") && !strings.Contains(input, " ") {
		if _, err := pkgsearch.ValidateModule(input); err != nil {
			fmt.Println(errorStyle.Render("  invalid module: " + err.Error()))
			return nil
		}
		return []string{input}
	}

	// Search pkg.go.dev
	fmt.Println(dimStyle.Render("  searching..."))
	results, err := pkgsearch.Search(input)
	if err != nil {
		fmt.Println(errorStyle.Render("  error: " + err.Error()))
		var retry bool
		if runPrompt(
			huh.NewConfirm().
				Title("Retry search?").
				Affirmative("Yes").
				Negative("No").
				Value(&retry),
			theme,
		) == nil && retry {
			return runPackageSearchStep(theme)
		}
		return nil
	}

	if len(results) == 0 {
		fmt.Println(dimStyle.Render("  No packages found for '" + input + "'. Try different terms or add by path (e.g. github.com/owner/repo)."))
		return nil
	}

	opts := make([]huh.Option[string], 0, len(results))
	for _, r := range results {
		label := r.ModulePath
		if r.Description != "" {
			label = r.ModulePath + " - " + truncate(r.Description, 45)
		}
		opts = append(opts, huh.NewOption(label, r.ModulePath))
	}

	var chosen []string
	if err := runPrompt(
		huh.NewMultiSelect[string]().
			Title(fmt.Sprintf("Select packages (%d found)", len(results))).
			Options(opts...).
			Value(&chosen).
			Limit(20),
		theme,
	); err != nil {
		return nil
	}

	return chosen
}

func truncate(s string, max int) string {
	s = strings.TrimSpace(s)
	if len(s) <= max {
		return s
	}
	return s[:max-3] + "..."
}
