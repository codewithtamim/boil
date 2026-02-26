package generator

import (
	"embed"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"text/template"

	"github.com/codewithtamim/boil/internal/pkgsearch"
)

//go:embed templates/*
var templatesFS embed.FS

// TemplateData holds data passed to templates.
type TemplateData struct {
	Config         ProjectConfig
	ModuleName     string
	ProjectName    string
	DBPortDefault  string
	DBRepoDir      string
	DBImage        string
	DBServiceName  string
	GoModExtras    []string // "path version" for extra packages
}

// Generate creates a new project at outputDir based on cfg.
func Generate(cfg ProjectConfig, outputDir string) error {
	base := filepath.Join(outputDir, cfg.ProjectName)
	if err := os.MkdirAll(base, 0755); err != nil {
		return fmt.Errorf("create project dir: %w", err)
	}

	data := buildTemplateData(cfg)

	if err := writeFile(base, "cmd/main.go", "cmd_main_"+cfg.WebFramework+".go.tmpl", data); err != nil {
		return err
	}
	if err := writeFile(base, "internal/config/config.go", configTemplateName(cfg), data); err != nil {
		return err
	}
	if err := writeFile(base, "internal/delivery/http/router.go", "router_"+cfg.WebFramework+".go.tmpl", data); err != nil {
		return err
	}
	if err := writeFile(base, "internal/delivery/http/middleware/middleware.go", "middleware_"+cfg.WebFramework+".go.tmpl", data); err != nil {
		return err
	}
	if err := writeFile(base, "go.mod", "go_mod.tmpl", data); err != nil {
		return err
	}
	if err := writeFile(base, ".gitignore", "gitignore.tmpl", data); err != nil {
		return err
	}
	if err := writeFile(base, "README.md", "README.tmpl", data); err != nil {
		return err
	}

	if cfg.HasDatabase() {
		dbTmpl := "db_" + strings.ReplaceAll(cfg.Database, "-", "_") + ".go.tmpl"
		if err := writeFile(base, "internal/repository/"+cfg.DBRepoDir()+"/db.go", dbTmpl, data); err != nil {
			return err
		}
	}

	if cfg.UseGodotenv {
		if err := writeFile(base, ".env.example", "env_example.tmpl", data); err != nil {
			return err
		}
	}

	if cfg.IncludeMakefile {
		if err := writeFile(base, "Makefile", "Makefile.tmpl", data); err != nil {
			return err
		}
	}

	if cfg.IncludeDocker {
		if err := writeFile(base, "Dockerfile", "Dockerfile.tmpl", data); err != nil {
			return err
		}
		if err := writeFile(base, "docker-compose.yml", "docker_compose.tmpl", data); err != nil {
			return err
		}
	}

	if cfg.IncludeAir {
		if err := writeFile(base, ".air.toml", "air.toml.tmpl", data); err != nil {
			return err
		}
	}

	// Create empty domain and usecase dirs for clean architecture structure
	for _, d := range []string{"internal/domain", "internal/usecase", "internal/delivery/http/handler"} {
		if err := os.MkdirAll(filepath.Join(base, d), 0755); err != nil {
			return fmt.Errorf("create dir %s: %w", d, err)
		}
	}

	// Add .gitkeep to empty dirs so they are tracked
	for _, d := range []string{"internal/domain", "internal/usecase", "internal/delivery/http/handler"} {
		keepPath := filepath.Join(base, d, ".gitkeep")
		if err := os.WriteFile(keepPath, []byte{}, 0644); err != nil {
			return fmt.Errorf("write .gitkeep: %w", err)
		}
	}

	return nil
}

func configTemplateName(cfg ProjectConfig) string {
	if cfg.UseGodotenv {
		return "config_godotenv.go.tmpl"
	}
	return "config_plain.go.tmpl"
}

func buildTemplateData(cfg ProjectConfig) TemplateData {
	data := TemplateData{
		Config:        cfg,
		ModuleName:    cfg.ModuleName,
		ProjectName:   cfg.ProjectName,
		DBRepoDir:     cfg.DBRepoDir(),
		DBServiceName: "db",
	}
	switch cfg.Database {
	case "mysql-gorm", "mysql-sqlx":
		data.DBPortDefault = "3306"
		data.DBImage = "mysql:8"
	case "postgres-gorm", "postgres-sqlx":
		data.DBPortDefault = "5432"
		data.DBImage = "postgres:16"
	default:
		data.DBPortDefault = "3306"
	}
	// Resolve versions for extra packages
	for _, path := range cfg.ExtraPackages {
		path = strings.TrimSpace(path)
		if path == "" {
			continue
		}
		version, err := pkgsearch.GetLatestVersion(path)
		if err != nil {
			version = "v0.0.0" // fallback; go mod tidy will fix
		}
		data.GoModExtras = append(data.GoModExtras, path+" "+version)
	}
	return data
}

func writeFile(base, relPath, tmplName string, data TemplateData) error {
	tmplBytes, err := templatesFS.ReadFile("templates/" + tmplName)
	if err != nil {
		return fmt.Errorf("read template %s: %w", tmplName, err)
	}

	tmpl, err := template.New(tmplName).Parse(string(tmplBytes))
	if err != nil {
		return fmt.Errorf("parse template %s: %w", tmplName, err)
	}

	fullPath := filepath.Join(base, relPath)
	if err := os.MkdirAll(filepath.Dir(fullPath), 0755); err != nil {
		return fmt.Errorf("create dir for %s: %w", relPath, err)
	}

	f, err := os.Create(fullPath)
	if err != nil {
		return fmt.Errorf("create %s: %w", relPath, err)
	}
	defer f.Close()

	if err := tmpl.Execute(f, data); err != nil {
		return fmt.Errorf("execute template %s: %w", tmplName, err)
	}

	return nil
}
