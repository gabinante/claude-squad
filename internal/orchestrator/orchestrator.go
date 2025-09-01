package orchestrator

import (
	"context"
	"fmt"
	"sync"
	"time"

	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/service/bedrockruntime"
	"github.com/google/uuid"
	"github.com/srdev/orchestrator/internal/agent"
	"github.com/srdev/orchestrator/internal/broker"
	"github.com/srdev/orchestrator/internal/session"
)

// Workflow represents a coordinated workflow between agents
type Workflow struct {
	ID           string                       `json:"id"`
	Name         string                       `json:"name"`
	Description  string                       `json:"description"`
	Agents       []agent.AgentType            `json:"agents"`
	Dependencies map[agent.AgentType][]agent.AgentType `json:"dependencies"`
	Status       string                       `json:"status"`
	CreatedAt    time.Time                    `json:"created_at"`
	CompletedAt  *time.Time                   `json:"completed_at"`
	Results      map[agent.AgentType]interface{} `json:"results"`
	Errors       []string                     `json:"errors"`
}

// Orchestrator manages agent workflows
type Orchestrator struct {
	mu          sync.RWMutex
	registry    *agent.Registry
	broker      *broker.Broker
	sessionStore *session.Store
	bedrock     *bedrockruntime.Client
	workflows   map[string]*Workflow
	config      *Config
}

// Config holds orchestrator configuration
type Config struct {
	Region       string
	DBPath       string
	MaxAgents    int
	MessageHistory int
}

// New creates a new orchestrator
func New(cfg *Config) (*Orchestrator, error) {
	// Initialize AWS config
	awsCfg, err := config.LoadDefaultConfig(context.Background(),
		config.WithRegion(cfg.Region),
	)
	if err != nil {
		return nil, fmt.Errorf("failed to load AWS config: %w", err)
	}

	// Initialize components
	sessionStore, err := session.NewStore(cfg.DBPath)
	if err != nil {
		return nil, fmt.Errorf("failed to create session store: %w", err)
	}

	return &Orchestrator{
		registry:     agent.NewRegistry(),
		broker:       broker.NewBroker(cfg.MessageHistory),
		sessionStore: sessionStore,
		bedrock:      bedrockruntime.NewFromConfig(awsCfg),
		workflows:    make(map[string]*Workflow),
		config:       cfg,
	}, nil
}

// Start starts the orchestrator
func (o *Orchestrator) Start() error {
	o.broker.Start()
	return nil
}

// Stop stops the orchestrator
func (o *Orchestrator) Stop() error {
	o.broker.Stop()
	return o.sessionStore.Close()
}

// ProposeWorkflow proposes a workflow for a task
func (o *Orchestrator) ProposeWorkflow(taskDescription string) (*Workflow, error) {
	// Get recommended agents
	recommendedAgents := o.registry.GetAgentsForTask(taskDescription)
	
	if len(recommendedAgents) == 0 {
		return nil, fmt.Errorf("no suitable agents found for task")
	}

	// Create workflow
	workflow := &Workflow{
		ID:          uuid.New().String(),
		Name:        fmt.Sprintf("Workflow-%s", time.Now().Format("20060102-150405")),
		Description: taskDescription,
		Agents:      make([]agent.AgentType, 0),
		Dependencies: make(map[agent.AgentType][]agent.AgentType),
		Status:      "proposed",
		CreatedAt:   time.Now(),
		Results:     make(map[agent.AgentType]interface{}),
		Errors:      []string{},
	}

	// Build agent list and dependencies
	for _, agentTemplate := range recommendedAgents {
		workflow.Agents = append(workflow.Agents, agentTemplate.Type)
		workflow.Dependencies[agentTemplate.Type] = agentTemplate.Dependencies
	}

	// Store workflow
	o.mu.Lock()
	o.workflows[workflow.ID] = workflow
	o.mu.Unlock()

	return workflow, nil
}

// ExecuteWorkflow executes a proposed workflow
func (o *Orchestrator) ExecuteWorkflow(workflowID string, inputData map[string]interface{}) error {
	o.mu.RLock()
	workflow, exists := o.workflows[workflowID]
	o.mu.RUnlock()

	if !exists {
		return fmt.Errorf("workflow %s not found", workflowID)
	}

	workflow.Status = "executing"

	// Get execution order
	executionOrder := o.topologicalSort(workflow.Agents, workflow.Dependencies)

	// Execute agents in order
	for _, agentType := range executionOrder {
		// Create session for this agent
		agentSession, err := o.sessionStore.CreateSession(
			string(agentType),
			workflowID,
			inputData,
		)
		if err != nil {
			workflow.Errors = append(workflow.Errors, err.Error())
			continue
		}

		// Register agent with broker
		_ = o.broker.RegisterAgent(agentSession.SessionID)
		defer o.broker.UnregisterAgent(agentSession.SessionID)

		// Execute agent (simplified - in real implementation would invoke Claude Code)
		result, err := o.executeAgent(agentType, agentSession, workflow)
		if err != nil {
			workflow.Errors = append(workflow.Errors, err.Error())
			workflow.Status = "failed"
			return err
		}

		// Store result
		workflow.Results[agentType] = result

		// Notify dependent agents
		o.broker.Broadcast(agentSession.SessionID, broker.MessageTypeNotification, map[string]interface{}{
			"event":     "agent_completed",
			"agent":     string(agentType),
			"workflow":  workflowID,
			"result":    result,
		})
	}

	// Mark workflow as completed
	now := time.Now()
	workflow.CompletedAt = &now
	workflow.Status = "completed"

	return nil
}

// executeAgent executes a single agent (simplified implementation)
func (o *Orchestrator) executeAgent(agentType agent.AgentType, agentSession *session.State, workflow *Workflow) (interface{}, error) {
	// Get agent template
	agentTemplate, err := o.registry.Get(agentType)
	if err != nil {
		return nil, err
	}

	// Update session status
	o.sessionStore.UpdateSession(agentSession.SessionID, map[string]interface{}{
		"status": "executing",
	})

	// In a real implementation, this would:
	// 1. Invoke Claude via Bedrock with the agent's system prompt
	// 2. Execute Claude Code instances
	// 3. Handle tool calls
	// 4. Process results

	// For now, return a mock result
	result := map[string]interface{}{
		"agent":      string(agentType),
		"status":     "completed",
		"output":     fmt.Sprintf("Executed %s agent", agentTemplate.Name),
		"timestamp":  time.Now(),
		"capabilities_used": []string{},
	}

	// Update session with results
	o.sessionStore.UpdateSession(agentSession.SessionID, map[string]interface{}{
		"status":      "completed",
		"output_data": result,
	})

	return result, nil
}

// topologicalSort sorts agents in execution order based on dependencies
func (o *Orchestrator) topologicalSort(agents []agent.AgentType, dependencies map[agent.AgentType][]agent.AgentType) []agent.AgentType {
	// Calculate in-degree
	inDegree := make(map[agent.AgentType]int)
	adjList := make(map[agent.AgentType][]agent.AgentType)

	for _, a := range agents {
		inDegree[a] = 0
		adjList[a] = []agent.AgentType{}
	}

	for a, deps := range dependencies {
		for _, dep := range deps {
			adjList[dep] = append(adjList[dep], a)
			inDegree[a]++
		}
	}

	// Find nodes with no dependencies
	queue := []agent.AgentType{}
	for a, degree := range inDegree {
		if degree == 0 {
			queue = append(queue, a)
		}
	}

	// Process queue
	result := []agent.AgentType{}
	for len(queue) > 0 {
		current := queue[0]
		queue = queue[1:]
		result = append(result, current)

		// Update neighbors
		for _, neighbor := range adjList[current] {
			inDegree[neighbor]--
			if inDegree[neighbor] == 0 {
				queue = append(queue, neighbor)
			}
		}
	}

	return result
}

// GetWorkflow returns a workflow by ID
func (o *Orchestrator) GetWorkflow(workflowID string) (*Workflow, error) {
	o.mu.RLock()
	defer o.mu.RUnlock()

	workflow, exists := o.workflows[workflowID]
	if !exists {
		return nil, fmt.Errorf("workflow %s not found", workflowID)
	}

	return workflow, nil
}

// ListWorkflows returns all workflows
func (o *Orchestrator) ListWorkflows() []*Workflow {
	o.mu.RLock()
	defer o.mu.RUnlock()

	workflows := make([]*Workflow, 0, len(o.workflows))
	for _, w := range o.workflows {
		workflows = append(workflows, w)
	}

	return workflows
}

// GetSessionMetrics returns metrics for a session
func (o *Orchestrator) GetSessionMetrics(sessionID string) (map[string]interface{}, error) {
	sessionState, err := o.sessionStore.GetSession(sessionID)
	if err != nil {
		return nil, err
	}

	return map[string]interface{}{
		"session_id":    sessionState.SessionID,
		"agent_type":    sessionState.AgentType,
		"status":        sessionState.Status,
		"cpu_time":      sessionState.CPUTime,
		"memory_usage":  sessionState.MemoryUsage,
		"api_calls":     sessionState.APIcalls,
		"tokens_used":   sessionState.TokensUsed,
		"messages_sent": len(sessionState.MessagesSent),
		"messages_received": len(sessionState.MessagesReceived),
	}, nil
}

// GetBrokerStats returns broker statistics
func (o *Orchestrator) GetBrokerStats() map[string]interface{} {
	return o.broker.GetStats()
}