package generator

// ProjectConfig holds user selections for project generation.
type ProjectConfig struct {
	ModuleName      string   // e.g. github.com/user/myapp
	ProjectName     string   // directory name
	WebFramework    string   // "fiber" | "echo" | "gin" | "chi" | "nethttp"
	Database        string   // "none" | "mysql-gorm" | "postgres-gorm" | "mysql-sqlx" | "postgres-sqlx"
	UseGodotenv     bool
	IncludeSample   bool     // health + optional DB connection
	IncludeDocker   bool
	IncludeMakefile bool
	IncludeAir      bool     // .air.toml for hot reload
	ExtraPackages   []string // additional module paths (e.g. github.com/rs/zerolog)
}

// DefaultConfig returns default config for non-interactive mode.
func DefaultConfig(projectName string) ProjectConfig {
	return ProjectConfig{
		ModuleName:      "github.com/user/" + projectName,
		ProjectName:     projectName,
		WebFramework:    "fiber",
		Database:        "mysql-gorm",
		UseGodotenv:     true,
		IncludeSample:   true,
		IncludeDocker:   false,
		IncludeMakefile: true,
		IncludeAir:      false,
	}
}

// HasDatabase returns true if a database was selected.
func (c ProjectConfig) HasDatabase() bool {
	return c.Database != "none"
}

// DBDriver returns the database driver name for go.mod.
func (c ProjectConfig) DBDriver() string {
	switch c.Database {
	case "mysql-gorm", "mysql-sqlx":
		return "mysql"
	case "postgres-gorm", "postgres-sqlx":
		return "postgres"
	default:
		return ""
	}
}

// DBRepoDir returns the repository subdirectory (e.g. "mysql", "postgres").
func (c ProjectConfig) DBRepoDir() string {
	switch c.Database {
	case "mysql-gorm", "mysql-sqlx":
		return "mysql"
	case "postgres-gorm", "postgres-sqlx":
		return "postgres"
	default:
		return ""
	}
}

// UsesGORM returns true if GORM was selected.
func (c ProjectConfig) UsesGORM() bool {
	return c.Database == "mysql-gorm" || c.Database == "postgres-gorm"
}

// IsMySQL returns true if MySQL was selected.
func (c ProjectConfig) IsMySQL() bool {
	return c.Database == "mysql-gorm" || c.Database == "mysql-sqlx"
}

// IsPostgres returns true if PostgreSQL was selected.
func (c ProjectConfig) IsPostgres() bool {
	return c.Database == "postgres-gorm" || c.Database == "postgres-sqlx"
}
