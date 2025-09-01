package agent

import (
	"fmt"
	"strings"
)

// AgentType represents the type of specialized agent
type AgentType string

const (
	AgentTester      AgentType = "tester"
	AgentDocumenter  AgentType = "documenter"
	AgentDeveloper   AgentType = "developer"
	AgentReviewer    AgentType = "reviewer"
	AgentArchitect   AgentType = "architect"
	AgentDevOps      AgentType = "devops"
	AgentSecurity    AgentType = "security"
	AgentPerformance AgentType = "performance"
	AgentRefactor    AgentType = "refactor"
	AgentDebugger    AgentType = "debugger"
)

// Priority levels for agent tasks
type Priority int

const (
	PriorityCritical Priority = 1
	PriorityHigh     Priority = 2
	PriorityNormal   Priority = 3
	PriorityLow      Priority = 4
)

// Capability defines what an agent can do
type Capability struct {
	Name             string
	Description      string
	RequiredTools    []string
	OutputFormat     string
	TypicalDuration  int // seconds
}

// Template defines a specialized agent
type Template struct {
	Type          AgentType
	Name          string
	Description   string
	SystemPrompt  string
	Capabilities  []Capability
	Dependencies  []AgentType
	Triggers      []string
	Priority      Priority
	MaxConcurrent int
	RetryOnFailure bool
	Timeout       int // seconds
}

// Registry manages all available agent templates
type Registry struct {
	agents map[AgentType]*Template
}

// NewRegistry creates a new agent registry with default agents
func NewRegistry() *Registry {
	r := &Registry{
		agents: make(map[AgentType]*Template),
	}
	r.registerDefaultAgents()
	return r
}

func (r *Registry) registerDefaultAgents() {
	// Test Engineer
	r.Register(&Template{
		Type:        AgentTester,
		Name:        "Test Engineer",
		Description: "Writes and executes tests, reports bugs and test coverage",
		SystemPrompt: `You are a specialized testing agent. Your responsibilities:
1. Write comprehensive unit tests for new code
2. Create integration tests for system components
3. Execute test suites and analyze results
4. Report bugs with detailed reproduction steps
5. Track test coverage and suggest improvements
6. Create test fixtures and mock data
7. Validate edge cases and error handling

Always ensure tests are isolated, repeatable, and meaningful.`,
		Capabilities: []Capability{
			{
				Name:            "write_tests",
				Description:     "Write unit and integration tests",
				RequiredTools:   []string{"file_write", "code_analysis"},
				TypicalDuration: 300,
			},
			{
				Name:            "execute_tests",
				Description:     "Run test suites and analyze results",
				RequiredTools:   []string{"command_execution", "log_analysis"},
				OutputFormat:    "json",
				TypicalDuration: 180,
			},
			{
				Name:            "report_bugs",
				Description:     "Create detailed bug reports",
				OutputFormat:    "markdown",
				TypicalDuration: 120,
			},
		},
		Triggers: []string{"code_change", "new_feature", "bug_fix"},
		Priority: PriorityHigh,
		Timeout:  600,
	})

	// Documentation Specialist
	r.Register(&Template{
		Type:        AgentDocumenter,
		Name:        "Documentation Specialist",
		Description: "Maintains accurate documentation, API docs, and README files",
		SystemPrompt: `You are a specialized documentation agent. Your responsibilities:
1. Keep README files up-to-date with latest changes
2. Generate API documentation from code
3. Write user guides and tutorials
4. Create architecture diagrams and flowcharts
5. Document configuration options and environment variables
6. Maintain changelog and version history
7. Write inline code comments and docstrings

Ensure documentation is clear, concise, and always synchronized with code.`,
		Capabilities: []Capability{
			{
				Name:            "update_readme",
				Description:     "Update README with latest project information",
				RequiredTools:   []string{"file_read", "file_write"},
				OutputFormat:    "markdown",
				TypicalDuration: 300,
			},
			{
				Name:            "generate_api_docs",
				Description:     "Generate API documentation from code",
				RequiredTools:   []string{"code_parser", "doc_generator"},
				OutputFormat:    "markdown",
				TypicalDuration: 450,
			},
		},
		Dependencies: []AgentType{AgentDeveloper},
		Triggers:     []string{"api_change", "new_feature"},
		Priority:     PriorityNormal,
		Timeout:      600,
	})

	// Feature Developer
	r.Register(&Template{
		Type:        AgentDeveloper,
		Name:        "Feature Developer",
		Description: "Implements new features and functionality",
		SystemPrompt: `You are a specialized feature development agent. Your responsibilities:
1. Implement new features according to specifications
2. Write clean, maintainable, and efficient code
3. Follow project coding standards and patterns
4. Create necessary interfaces and abstractions
5. Implement error handling and validation
6. Add logging and monitoring points
7. Ensure backward compatibility when required

Focus on writing production-ready code that integrates well with existing systems.`,
		Capabilities: []Capability{
			{
				Name:            "implement_feature",
				Description:     "Implement new feature from specification",
				RequiredTools:   []string{"file_write", "code_analysis"},
				TypicalDuration: 1800,
			},
			{
				Name:            "create_api_endpoint",
				Description:     "Create new API endpoints",
				RequiredTools:   []string{"file_write", "route_generator"},
				TypicalDuration: 600,
			},
		},
		Priority: PriorityHigh,
		Timeout:  1800,
	})

	// Code Reviewer
	r.Register(&Template{
		Type:        AgentReviewer,
		Name:        "Code Reviewer",
		Description: "Reviews code for quality, security, and best practices",
		SystemPrompt: `You are a specialized code review agent. Your responsibilities:
1. Review code for bugs, security issues, and anti-patterns
2. Check adherence to coding standards and style guides
3. Suggest performance optimizations
4. Identify potential edge cases and error conditions
5. Verify proper error handling and logging
6. Check for code duplication and suggest refactoring
7. Ensure proper test coverage

Be constructive, specific, and provide examples for improvements.`,
		Capabilities: []Capability{
			{
				Name:            "security_review",
				Description:     "Review code for security vulnerabilities",
				RequiredTools:   []string{"security_scanner", "code_analysis"},
				OutputFormat:    "json",
				TypicalDuration: 600,
			},
			{
				Name:            "quality_review",
				Description:     "Review code quality and best practices",
				RequiredTools:   []string{"linter", "code_analysis"},
				OutputFormat:    "json",
				TypicalDuration: 300,
			},
		},
		Dependencies: []AgentType{AgentDeveloper},
		Triggers:     []string{"pull_request", "code_change"},
		Priority:     PriorityHigh,
		Timeout:      600,
	})

	// System Architect
	r.Register(&Template{
		Type:        AgentArchitect,
		Name:        "System Architect",
		Description: "Designs system architecture and makes structural decisions",
		SystemPrompt: `You are a specialized system architecture agent. Your responsibilities:
1. Design system architecture and component structure
2. Define interfaces and contracts between components
3. Make technology and framework decisions
4. Plan for scalability and performance
5. Design data models and schemas
6. Create architectural decision records (ADRs)
7. Define system boundaries and integration points

Focus on creating maintainable, scalable, and well-structured systems.`,
		Capabilities: []Capability{
			{
				Name:            "design_architecture",
				Description:     "Design system architecture",
				OutputFormat:    "markdown",
				TypicalDuration: 1200,
			},
			{
				Name:            "define_interfaces",
				Description:     "Define component interfaces",
				OutputFormat:    "json",
				TypicalDuration: 600,
			},
		},
		Priority: PriorityCritical,
		Timeout:  1200,
	})

	// Add remaining agents...
	// DevOps, Security, Performance, Refactor, Debugger
}

// Register adds a new agent template to the registry
func (r *Registry) Register(template *Template) {
	r.agents[template.Type] = template
}

// Get retrieves an agent template by type
func (r *Registry) Get(agentType AgentType) (*Template, error) {
	template, exists := r.agents[agentType]
	if !exists {
		return nil, fmt.Errorf("agent type %s not found", agentType)
	}
	return template, nil
}

// GetAgentsForTask recommends agents for a given task
func (r *Registry) GetAgentsForTask(taskDescription string) []*Template {
	taskLower := strings.ToLower(taskDescription)
	recommended := make([]*Template, 0)
	seen := make(map[AgentType]bool)

	// Keywords that trigger specific agents
	keywords := map[AgentType][]string{
		AgentTester:      {"test", "testing", "bug", "coverage", "quality"},
		AgentDocumenter:  {"document", "readme", "api doc", "guide", "tutorial"},
		AgentDeveloper:   {"feature", "implement", "create", "build", "develop"},
		AgentReviewer:    {"review", "check", "audit", "validate", "verify"},
		AgentArchitect:   {"design", "architecture", "structure", "pattern", "system"},
		AgentDevOps:      {"deploy", "ci/cd", "docker", "kubernetes", "pipeline"},
		AgentSecurity:    {"security", "vulnerability", "auth", "encryption"},
		AgentPerformance: {"performance", "optimize", "speed", "cache", "profile"},
		AgentRefactor:    {"refactor", "clean", "improve", "reorganize", "simplify"},
		AgentDebugger:    {"debug", "fix", "issue", "error", "problem"},
	}

	// Find matching agents
	for agentType, agentKeywords := range keywords {
		for _, keyword := range agentKeywords {
			if strings.Contains(taskLower, keyword) {
				if template, err := r.Get(agentType); err == nil && !seen[agentType] {
					recommended = append(recommended, template)
					seen[agentType] = true
				}
				break
			}
		}
	}

	// Add dependencies
	toAdd := make([]*Template, 0)
	for _, agent := range recommended {
		for _, depType := range agent.Dependencies {
			if !seen[depType] {
				if depAgent, err := r.Get(depType); err == nil {
					toAdd = append(toAdd, depAgent)
					seen[depType] = true
				}
			}
		}
	}
	recommended = append(recommended, toAdd...)

	return recommended
}

// ListAll returns all registered agents
func (r *Registry) ListAll() []*Template {
	agents := make([]*Template, 0, len(r.agents))
	for _, agent := range r.agents {
		agents = append(agents, agent)
	}
	return agents
}