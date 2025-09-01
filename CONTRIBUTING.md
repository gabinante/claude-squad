# Contributing to Orchestrator

First off, thank you for considering contributing to Orchestrator! It's people like you that make Orchestrator such a great tool for orchestrating multiple Claude Code instances.

## Code of Conduct

This project and everyone participating in it is governed by the [Orchestrator Code of Conduct](CODE_OF_CONDUCT.md). By participating, you are expected to uphold this code.

## How Can I Contribute?

### Reporting Bugs

Before creating bug reports, please check existing issues as you might find out that you don't need to create one. When you are creating a bug report, please include as many details as possible:

* **Use a clear and descriptive title**
* **Describe the exact steps to reproduce the problem**
* **Provide specific examples to demonstrate the steps**
* **Describe the behavior you observed and what you expected**
* **Include system information** (OS, Go version, etc.)
* **Include relevant logs and error messages**

### Suggesting Enhancements

Enhancement suggestions are tracked as GitHub issues. When creating an enhancement suggestion, please include:

* **Use a clear and descriptive title**
* **Provide a step-by-step description of the suggested enhancement**
* **Provide specific examples to demonstrate the steps**
* **Describe the current behavior and expected behavior**
* **Explain why this enhancement would be useful**

### Pull Requests

1. Fork the repo and create your branch from `main`
2. If you've added code that should be tested, add tests
3. If you've changed APIs, update the documentation
4. Ensure the test suite passes
5. Make sure your code follows the existing style
6. Issue that pull request!

## Development Setup

### Prerequisites

* Go 1.21 or higher
* Make
* SQLite3
* AWS CLI configured (for Bedrock integration)

### Getting Started

1. Clone your fork:
```bash
git clone https://github.com/YOUR_USERNAME/orchestrator.git
cd orchestrator
```

2. Install dependencies:
```bash
make deps
```

3. Run tests:
```bash
make test
```

4. Run the development version:
```bash
make dev
```

### Project Structure

```
orchestrator/
├── cmd/           # CLI commands
├── internal/      # Internal packages
│   ├── agent/     # Agent definitions and registry
│   ├── broker/    # Message broker implementation
│   ├── config/    # Configuration management
│   ├── orchestrator/ # Core orchestration logic
│   ├── session/   # Session state management
│   └── tui/       # Terminal UI components
├── examples/      # Usage examples
├── docs/          # Documentation
└── tests/         # Test files
```

## Coding Guidelines

### Go Code Style

* Follow standard Go conventions
* Run `gofmt` before committing
* Run `go vet` to catch common mistakes
* Use `golangci-lint` for comprehensive linting
* Write descriptive variable and function names
* Add comments for exported functions and types

### Commit Messages

* Use the present tense ("Add feature" not "Added feature")
* Use the imperative mood ("Move cursor to..." not "Moves cursor to...")
* Limit the first line to 72 characters or less
* Reference issues and pull requests liberally after the first line

Example:
```
Add workflow visualization to TUI

- Implement topological sorting for dependency resolution
- Add progress indicators for agent execution
- Color code agent status (pending/executing/complete/failed)

Fixes #123
```

### Testing

* Write unit tests for new functionality
* Maintain test coverage above 80%
* Use table-driven tests where appropriate
* Mock external dependencies
* Test error conditions

Example test structure:
```go
func TestBrokerSend(t *testing.T) {
    tests := []struct {
        name    string
        message *Message
        wantErr bool
    }{
        // test cases...
    }
    
    for _, tt := range tests {
        t.Run(tt.name, func(t *testing.T) {
            // test implementation
        })
    }
}
```

## Adding New Agent Types

To add a new agent type:

1. Add the agent type constant in `internal/agent/registry.go`
2. Create the agent template with capabilities
3. Add tests for the new agent
4. Update documentation
5. Add an example workflow using the new agent

## Documentation

* Update the README.md if needed
* Add/update code comments
* Update the docs/ folder for architectural changes
* Include examples for new features

## Release Process

1. Update CHANGELOG.md
2. Update version in Makefile
3. Create a pull request with release notes
4. After merge, tag the release
5. GitHub Actions will build and publish binaries

## Questions?

Feel free to open an issue with your question or reach out to the maintainers.

Thank you for contributing!