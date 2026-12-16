# Lightup Go SDK Development Container

This devcontainer provides a complete Go development environment for the Lightup SDK.

## Prerequisites

- **Docker Desktop** or **Podman**
- **VS Code** with **Dev Containers extension**

## Features

- **Go 1.23** - Minimum version from `go.mod`
- **Essential extensions** - Go, GitLens, GitHub integration
- **Development tools** - golangci-lint v2, pre-commit hooks (installed on create), Python and Node.js for the hooks
- **Zsh + Oh My Zsh** - Enhanced terminal experience

## Usage

1. Open project in VS Code
2. Command Palette → "Dev Containers: Reopen in Container"
3. Container builds automatically
4. Start developing!

## Available Commands

```bash
# Test the library
go test -v ./...

# Build examples
go build ./examples/basic_usage
go build ./examples/datasources
go build ./examples/workspace_crud

# Format code
go fmt ./...

# Run linter (if installed)
golangci-lint run
```

## Extensions Included

- **golang.go** - Official Go extension
- **eamodio.gitlens** - Git integration
- **github.vscode-pull-request-github** - GitHub PRs
- **github.vscode-github-actions** - GitHub Actions
- **davidanson.vscode-markdownlint** - Markdown linting

## Optional Extensions

Uncomment in devcontainer.json if needed:

- **streetsidesoftware.code-spell-checker** - Spell checking
