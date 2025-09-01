# Orchestrator - Multi-Agent Claude Code Coordinator

A lightweight, compiled Go binary that orchestrates multiple Claude Code instances as specialized agents for complex software engineering tasks. Easy to install and distribute on macOS without any runtime dependencies.

## Features

- **🎯 Specialized Agents**: 10 pre-configured agent types (Tester, Developer, Reviewer, etc.)
- **📦 Single Binary**: Compiled Go executable - no Python, no dependencies
- **💾 Local State Management**: SQLite-based session storage with full state tracking
- **📬 Message Broker**: Built-in inter-agent communication system
- **🔄 Workflow Orchestration**: Automatic dependency resolution and execution ordering
- **🖥️ TUI Dashboard**: Beautiful terminal interface for monitoring (coming soon)
- **🍎 macOS Optimized**: Native support for Intel and Apple Silicon

## Architecture

### How Messages Are Transmitted

The orchestrator uses a **local message broker** implemented in Go:

```go
// Each agent registers with the broker
channel := broker.RegisterAgent(agentID)

// Messages are passed through channels
broker.Send(&Message{
    Sender:   "tester_agent",
    Receiver: "developer_agent", 
    Type:     "request",
    Content:  map[string]interface{}{"fix": bugReport},
})
```

- **Direct messaging**: Agent-to-agent communication via Go channels
- **Broadcast**: One-to-many notifications
- **Request/Reply**: Synchronous communication with timeouts
- **Message history**: Configurable in-memory buffer for debugging

### How Session State is Tracked

Session state is persisted in **SQLite** with in-memory caching:

```
~/.orchestrator/
├── orchestrator.db      # SQLite database
│   ├── sessions         # Session metadata
│   ├── session_data     # Input/output data (JSON)
│   └── session_messages # Message history
└── config.yaml          # Configuration
```

Each session tracks:
- **Agent type & workflow ID**
- **Input/output data** (stored as JSON)
- **Internal state** for resumability
- **Command history** 
- **Messages sent/received**
- **Performance metrics** (CPU, memory, tokens)

## Installation

### Quick Install (macOS)

```bash
# Clone and build
git clone https://github.com/srdev/orchestrator
cd orchestrator
make install

# Or download pre-built binary
curl -L https://github.com/srdev/orchestrator/releases/latest/download/orchestrator-darwin-$(uname -m) -o /usr/local/bin/orchestrator
chmod +x /usr/local/bin/orchestrator
```

### Build from Source

```bash
# Prerequisites: Go 1.21+
make build        # Build for current platform
make install      # Install to /usr/local/bin
make macos-app    # Create .app bundle
```

## Usage

### Quick Start with TUI

```bash
# Build the project
make build

# Launch the TUI dashboard
./build/orchestrator tui

# Or use the launcher script
./launch.sh
```

### TUI Controls

- **Tab**: Switch between views
- **1-5**: Jump to specific view (Dashboard, Workflows, Agents, Messages, Sessions)
- **n**: Create new task (in Dashboard view)
- **r**: Refresh data
- **Enter**: Submit task when in input field
- **?**: Show help
- **q**: Quit

### Command Line Usage

```bash
# Show help
orchestrator --help

# List available agents
orchestrator agent list

# Propose a workflow for a task
orchestrator workflow propose "Create a REST API with authentication and tests"

# List all workflows
orchestrator workflow list

# View sessions
orchestrator session list
```

### Example Workflow

When you run:
```bash
orchestrator workflow propose "Debug performance issues and optimize database queries"
```

The orchestrator will:
1. **Analyze** the task and identify needed agents
2. **Propose** a team: Debugger → Performance Engineer → Tester
3. **Create** SQLite sessions for each agent
4. **Execute** agents in dependency order
5. **Pass messages** between agents via the broker
6. **Store** all state locally for inspection

## Agent Types

| Agent | Purpose | Key Capabilities |
|-------|---------|-----------------|
| **Tester** | Testing & QA | Write tests, execute suites, report bugs |
| **Developer** | Feature implementation | Build features, create APIs, write code |
| **Reviewer** | Code review | Security checks, quality review, best practices |
| **Architect** | System design | Architecture, interfaces, data models |
| **Debugger** | Bug fixing | Reproduce bugs, root cause analysis, fixes |
| **Performance** | Optimization | Profiling, caching, query optimization |
| **Security** | Security audits | Vulnerability scanning, auth implementation |
| **DevOps** | Infrastructure | CI/CD, Docker, deployment |
| **Documenter** | Documentation | READMEs, API docs, guides |
| **Refactor** | Code improvement | Remove duplication, simplify code |

## Project Structure

```
orchestrator/
├── main.go                     # Entry point
├── internal/
│   ├── agent/                  # Agent registry & templates
│   │   └── registry.go
│   ├── broker/                 # Message broker
│   │   └── broker.go
│   ├── session/                # Session state storage
│   │   └── store.go
│   └── orchestrator/           # Core orchestration logic
│       └── orchestrator.go
├── cmd/                        # CLI commands
│   └── commands.go
└── Makefile                    # Build system
```

## Configuration

Default config location: `~/.orchestrator/config.yaml`

```yaml
aws:
  region: us-east-1
  
database:
  path: ~/.orchestrator/orchestrator.db
  
orchestrator:
  max_agents: 10
  message_history: 1000
  
claude_code:
  path: claude-code
  max_concurrent: 3
```

## Development

```bash
make deps         # Install dependencies
make test         # Run tests
make fmt          # Format code
make lint         # Run linter
make dev          # Run with hot reload
```

## Distribution

```bash
make dist         # Create platform packages
make release      # Build release artifacts
make homebrew     # Generate Homebrew formula
```

## Benefits of Go Implementation

1. **Single Binary**: No Python environment, virtual envs, or pip packages
2. **Fast Startup**: Compiled code starts instantly
3. **Cross-platform**: Easy compilation for different OS/architectures  
4. **Concurrent**: Go's goroutines handle multiple agents efficiently
5. **Type Safety**: Compile-time checking prevents runtime errors
6. **Easy Distribution**: Just copy the binary - it works

## License

MIT