package generator

import (
	"os"
	"path/filepath"
	"testing"
)

func TestGenerate_MinimalProject(t *testing.T) {
	dir := t.TempDir()
	cfg := ProjectConfig{
		ModuleName:      "github.com/test/minimal",
		ProjectName:     "minimal",
		WebFramework:    "fiber",
		Database:        "none",
		UseGodotenv:     false,
		IncludeSample:   true,
		IncludeDocker:   false,
		IncludeMakefile: true,
	}

	err := Generate(cfg, dir)
	if err != nil {
		t.Fatalf("Generate failed: %v", err)
	}

	base := filepath.Join(dir, "minimal")
	expectedFiles := []string{
		"cmd/main.go",
		"internal/config/config.go",
		"internal/delivery/http/router.go",
		"internal/delivery/http/middleware/middleware.go",
		"go.mod",
		"Makefile",
	}

	for _, rel := range expectedFiles {
		p := filepath.Join(base, rel)
		if _, err := os.Stat(p); os.IsNotExist(err) {
			t.Errorf("expected file %s to exist", rel)
		}
	}

	// Should not have db.go when database is none
	dbPath := filepath.Join(base, "internal/repository/mysql/db.go")
	if _, err := os.Stat(dbPath); err == nil {
		t.Error("expected no db.go when database is none")
	}
}

func TestGenerate_WithDatabase(t *testing.T) {
	dir := t.TempDir()
	cfg := ProjectConfig{
		ModuleName:      "github.com/test/withdb",
		ProjectName:     "withdb",
		WebFramework:    "fiber",
		Database:        "mysql-gorm",
		UseGodotenv:     true,
		IncludeSample:   true,
		IncludeDocker:   true,
		IncludeMakefile: true,
	}

	err := Generate(cfg, dir)
	if err != nil {
		t.Fatalf("Generate failed: %v", err)
	}

	base := filepath.Join(dir, "withdb")
	dbPath := filepath.Join(base, "internal/repository/mysql/db.go")
	if _, err := os.Stat(dbPath); os.IsNotExist(err) {
		t.Error("expected db.go when database is mysql-gorm")
	}

	envPath := filepath.Join(base, ".env.example")
	if _, err := os.Stat(envPath); os.IsNotExist(err) {
		t.Error("expected .env.example when UseGodotenv is true")
	}

	dockerPath := filepath.Join(base, "Dockerfile")
	if _, err := os.Stat(dockerPath); os.IsNotExist(err) {
		t.Error("expected Dockerfile when IncludeDocker is true")
	}
}

func TestGenerate_WithAir(t *testing.T) {
	dir := t.TempDir()
	cfg := ProjectConfig{
		ModuleName:      "github.com/test/withair",
		ProjectName:     "withair",
		WebFramework:    "fiber",
		Database:        "none",
		UseGodotenv:     false,
		IncludeSample:   false,
		IncludeDocker:   false,
		IncludeMakefile: true,
		IncludeAir:      true,
	}

	err := Generate(cfg, dir)
	if err != nil {
		t.Fatalf("Generate failed: %v", err)
	}

	base := filepath.Join(dir, "withair")
	airPath := filepath.Join(base, ".air.toml")
	if _, err := os.Stat(airPath); os.IsNotExist(err) {
		t.Error("expected .air.toml when IncludeAir is true")
	}
}

func TestDefaultConfig(t *testing.T) {
	cfg := DefaultConfig("myapp")
	if cfg.ProjectName != "myapp" {
		t.Errorf("ProjectName = %q, want myapp", cfg.ProjectName)
	}
	if cfg.ModuleName != "github.com/user/myapp" {
		t.Errorf("ModuleName = %q, want github.com/user/myapp", cfg.ModuleName)
	}
	if cfg.WebFramework != "fiber" {
		t.Errorf("WebFramework = %q, want fiber", cfg.WebFramework)
	}
	if cfg.Database != "mysql-gorm" {
		t.Errorf("Database = %q, want mysql-gorm", cfg.Database)
	}
}
