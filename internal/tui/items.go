package tui

import (
	"fmt"
	"io"
	"strings"

	"github.com/charmbracelet/bubbles/list"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/srdev/orchestrator/internal/agent"
	"github.com/srdev/orchestrator/internal/orchestrator"
)

// Workflow list item
type workflowItem struct {
	workflow *orchestrator.Workflow
}

func (i workflowItem) FilterValue() string { return i.workflow.Name }

func (i workflowItem) Title() string {
	status := "⏳"
	switch i.workflow.Status {
	case "completed":
		status = "✅"
	case "failed":
		status = "❌"
	case "executing":
		status = "🔄"
	case "proposed":
		status = "📋"
	}
	return fmt.Sprintf("%s %s", status, i.workflow.Name)
}

func (i workflowItem) Description() string {
	return fmt.Sprintf("%s | Agents: %d", 
		i.workflow.Description, 
		len(i.workflow.Agents))
}

// Workflow item delegate
type workflowItemDelegate struct{}

func (d workflowItemDelegate) Height() int                             { return 3 }
func (d workflowItemDelegate) Spacing() int                            { return 1 }
func (d workflowItemDelegate) Update(_ tea.Msg, _ *list.Model) tea.Cmd { return nil }

func (d workflowItemDelegate) Render(w io.Writer, m list.Model, index int, listItem list.Item) {
	i, ok := listItem.(workflowItem)
	if !ok {
		return
	}
	
	str := fmt.Sprintf("%s\n%s", i.Title(), i.Description())
	
	fn := lipgloss.NewStyle().Padding(0, 2).Render
	if index == m.Index() {
		fn = func(s ...string) string {
			return lipgloss.NewStyle().
				Padding(0, 1).
				Foreground(lipgloss.Color("170")).
				Render("> " + strings.Join(s, " "))
		}
	}
	
	fmt.Fprint(w, fn(str))
}

// Agent list item
type agentItem struct {
	agent *agent.Template
}

func (i agentItem) FilterValue() string { return i.agent.Name }

func (i agentItem) Title() string {
	icon := "🤖"
	switch i.agent.Type {
	case agent.AgentTester:
		icon = "🧪"
	case agent.AgentDeveloper:
		icon = "👨‍💻"
	case agent.AgentReviewer:
		icon = "👁️"
	case agent.AgentArchitect:
		icon = "🏗️"
	case agent.AgentDocumenter:
		icon = "📝"
	case agent.AgentSecurity:
		icon = "🔒"
	case agent.AgentPerformance:
		icon = "⚡"
	case agent.AgentDebugger:
		icon = "🐛"
	case agent.AgentDevOps:
		icon = "🚀"
	case agent.AgentRefactor:
		icon = "♻️"
	}
	return fmt.Sprintf("%s %s", icon, i.agent.Name)
}

func (i agentItem) Description() string {
	return i.agent.Description
}

// Agent item delegate
type agentItemDelegate struct{}

func (d agentItemDelegate) Height() int                             { return 3 }
func (d agentItemDelegate) Spacing() int                            { return 1 }
func (d agentItemDelegate) Update(_ tea.Msg, _ *list.Model) tea.Cmd { return nil }

func (d agentItemDelegate) Render(w io.Writer, m list.Model, index int, listItem list.Item) {
	i, ok := listItem.(agentItem)
	if !ok {
		return
	}
	
	str := fmt.Sprintf("%s\n%s", i.Title(), i.Description())
	
	fn := lipgloss.NewStyle().Padding(0, 2).Render
	if index == m.Index() {
		fn = func(s ...string) string {
			return lipgloss.NewStyle().
				Padding(0, 1).
				Foreground(lipgloss.Color("170")).
				Render("> " + strings.Join(s, " "))
		}
	}
	
	fmt.Fprint(w, fn(str))
}