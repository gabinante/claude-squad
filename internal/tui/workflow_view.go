package tui

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/lipgloss"
	"github.com/srdev/orchestrator/internal/agent"
	"github.com/srdev/orchestrator/internal/orchestrator"
)

// WorkflowView renders a visual representation of a workflow
type WorkflowView struct {
	workflow *orchestrator.Workflow
	width    int
	height   int
}

// NewWorkflowView creates a new workflow view
func NewWorkflowView(workflow *orchestrator.Workflow, width, height int) *WorkflowView {
	return &WorkflowView{
		workflow: workflow,
		width:    width,
		height:   height,
	}
}

// Render renders the workflow visualization
func (v *WorkflowView) Render() string {
	if v.workflow == nil {
		return "No workflow selected"
	}
	
	// Styles
	boxStyle := lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		Padding(0, 1)
	
	completeStyle := boxStyle.Copy().
		BorderForeground(lipgloss.Color("42"))
	
	executingStyle := boxStyle.Copy().
		BorderForeground(lipgloss.Color("214"))
	
	pendingStyle := boxStyle.Copy().
		BorderForeground(lipgloss.Color("241"))
	
	failedStyle := boxStyle.Copy().
		BorderForeground(lipgloss.Color("196"))
	
	// Build the visualization
	var lines []string
	
	// Header
	header := fmt.Sprintf("📋 Workflow: %s", v.workflow.Name)
	status := fmt.Sprintf("Status: %s", v.workflow.Status)
	lines = append(lines, header, status, "")
	
	// Calculate execution order
	executionOrder := v.topologicalSort(v.workflow.Agents, v.workflow.Dependencies)
	
	// Render agents in order
	for i, agentType := range executionOrder {
		// Determine status
		var style lipgloss.Style
		icon := "⏳"
		
		if result, exists := v.workflow.Results[agentType]; exists {
			if result != nil {
				style = completeStyle
				icon = "✅"
			} else {
				style = failedStyle
				icon = "❌"
			}
		} else if v.workflow.Status == "executing" && i > 0 {
			// Check if dependencies are complete
			deps := v.workflow.Dependencies[agentType]
			allDepsComplete := true
			for _, dep := range deps {
				if _, exists := v.workflow.Results[dep]; !exists {
					allDepsComplete = false
					break
				}
			}
			if allDepsComplete {
				style = executingStyle
				icon = "🔄"
			} else {
				style = pendingStyle
				icon = "⏳"
			}
		} else {
			style = pendingStyle
			icon = "⏳"
		}
		
		// Get agent template for name
		agentName := string(agentType)
		if template, err := agent.NewRegistry().Get(agentType); err == nil {
			agentName = template.Name
		}
		
		// Render agent box
		agentBox := style.Render(fmt.Sprintf("%s %s", icon, agentName))
		
		// Add dependencies indicator
		if deps := v.workflow.Dependencies[agentType]; len(deps) > 0 {
			depNames := make([]string, len(deps))
			for i, dep := range deps {
				depNames[i] = string(dep)
			}
			agentBox += fmt.Sprintf(" ← %s", strings.Join(depNames, ", "))
		}
		
		lines = append(lines, agentBox)
		
		// Add connector (except for last item)
		if i < len(executionOrder)-1 {
			lines = append(lines, "  ↓")
		}
	}
	
	// Add progress bar
	if len(v.workflow.Agents) > 0 {
		completed := len(v.workflow.Results)
		total := len(v.workflow.Agents)
		progress := float64(completed) / float64(total)
		
		progressBar := v.renderProgressBar(progress, 30)
		lines = append(lines, "", fmt.Sprintf("Progress: %s %d/%d", progressBar, completed, total))
	}
	
	// Add errors if any
	if len(v.workflow.Errors) > 0 {
		lines = append(lines, "", "❌ Errors:")
		for _, err := range v.workflow.Errors {
			lines = append(lines, fmt.Sprintf("  • %s", err))
		}
	}
	
	return strings.Join(lines, "\n")
}

// renderProgressBar renders a progress bar
func (v *WorkflowView) renderProgressBar(progress float64, width int) string {
	filled := int(progress * float64(width))
	empty := width - filled
	
	filledStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("42"))
	emptyStyle := lipgloss.NewStyle().Foreground(lipgloss.Color("241"))
	
	bar := filledStyle.Render(strings.Repeat("█", filled)) +
		emptyStyle.Render(strings.Repeat("░", empty))
	
	return fmt.Sprintf("[%s]", bar)
}

// topologicalSort sorts agents in execution order
func (v *WorkflowView) topologicalSort(agents []agent.AgentType, dependencies map[agent.AgentType][]agent.AgentType) []agent.AgentType {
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