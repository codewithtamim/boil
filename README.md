# boil

Go project scaffolder with clean architecture. Interactive TUI to generate Fiber, Echo, Gin, Chi, or net/http projects with optional database, sample code, Docker, Makefile, and Air hot reload.

## Install (macOS)

**One-liner (clone, build, install):**

```bash
curl -sL https://raw.githubusercontent.com/codewithtamim/boil/main/install.sh | bash
```

Or clone and run:

```bash
git clone https://github.com/codewithtamim/boil.git
cd boil
./install.sh
```

Installs to `/usr/local/bin`. Override with `INSTALL_DIR=~/go/bin ./install.sh`.

## Usage

```bash
boil              # Interactive setup
boil init         # Same
boil init my-api  # Pre-fill project name
boil init -y      # Non-interactive, use defaults
```

## Requirements

- Go 1.24+
