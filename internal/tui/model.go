package tui

import (
	"fmt"
	"strings"
	"time"

	"github.com/charmbracelet/bubbles/help"
	"github.com/charmbracelet/bubbles/key"
	"github.com/charmbracelet/bubbles/list"
	"github.com/charmbracelet/bubbles/textarea"
	"github.com/charmbracelet/bubbles/viewport"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/srdev/orchestrator/internal/agent"
	"github.com/srdev/orchestrator/internal/broker"
	"github.com/srdev/orchestrator/internal/orchestrator"
)

// View modes
type viewMode int

const (
	viewDashboard viewMode = iota
	viewWorkflows
	viewAgents
	viewMessages
	viewSessions
)

// Model represents the TUI application state
type Model struct {
	orchestrator   *orchestrator.Orchestrator
	broker         *broker.Broker
	registry       *agent.Registry
	
	// UI components
	viewport       viewport.Model
	workflowList   list.Model
	agentList      list.Model
	messageLog     viewport.Model
	taskInput      textarea.Model
	help           help.Model
	
	// State
	currentView    viewMode
	workflows      []*orchestrator.Workflow
	agents         []*agent.Template
	messages       []broker.Message
	sessions       []SessionInfo
	selectedWorkflow *orchestrator.Workflow
	
	// Layout
	width          int
	height         int
	ready          bool
	showHelp       bool
	
	// Refresh
	lastUpdate     time.Time
	refreshTicker  *time.Ticker
}

// SessionInfo holds session display information
type SessionInfo struct {
	ID        string
	AgentType string
	Status    string
	Duration  time.Duration
}

// Message types for updates
type tickMsg time.Time
type workflowsMsg []*orchestrator.Workflow
type messagesMsg []broker.Message
type sessionsMsg []SessionInfo

// Keybindings
type keyMap struct {
	Up       key.Binding
	Down     key.Binding
	Left     key.Binding
	Right    key.Binding
	Enter    key.Binding
	Tab      key.Binding
	Help     key.Binding
	Quit     key.Binding
	Refresh  key.Binding
	NewTask  key.Binding
	ViewMode key.Binding
}

// ShortHelp returns keybindings to be shown in the mini help view. It's part
// of the key.Map interface.
func (k keyMap) ShortHelp() []key.Binding {
	return []key.Binding{k.Help, k.Quit}
}

// FullHelp returns keybindings for the expanded help view. It's part of the
// key.Map interface.
func (k keyMap) FullHelp() [][]key.Binding {
	return [][]key.Binding{
		{k.Up, k.Down, k.Left, k.Right},
		{k.Tab, k.Enter, k.NewTask, k.Refresh},
		{k.ViewMode, k.Help, k.Quit},
	}
}

var keys = keyMap{
	Up: key.NewBinding(
		key.WithKeys("up", "k"),
		key.WithHelp("↑/k", "up"),
	),
	Down: key.NewBinding(
		key.WithKeys("down", "j"),
		key.WithHelp("↓/j", "down"),
	),
	Left: key.NewBinding(
		key.WithKeys("left", "h"),
		key.WithHelp("←/h", "left"),
	),
	Right: key.NewBinding(
		key.WithKeys("right", "l"),
		key.WithHelp("→/l", "right"),
	),
	Enter: key.NewBinding(
		key.WithKeys("enter"),
		key.WithHelp("enter", "select"),
	),
	Tab: key.NewBinding(
		key.WithKeys("tab"),
		key.WithHelp("tab", "switch view"),
	),
	Help: key.NewBinding(
		key.WithKeys("?"),
		key.WithHelp("?", "help"),
	),
	Quit: key.NewBinding(
		key.WithKeys("q", "ctrl+c"),
		key.WithHelp("q", "quit"),
	),
	Refresh: key.NewBinding(
		key.WithKeys("r"),
		key.WithHelp("r", "refresh"),
	),
	NewTask: key.NewBinding(
		key.WithKeys("n"),
		key.WithHelp("n", "new task"),
	),
	ViewMode: key.NewBinding(
		key.WithKeys("1", "2", "3", "4", "5"),
		key.WithHelp("1-5", "change view"),
	),
}

// NewModel creates a new TUI model
func NewModel(orch *orchestrator.Orchestrator) *Model {
	m := &Model{
		orchestrator:  orch,
		registry:      agent.NewRegistry(),
		currentView:   viewDashboard,
		help:          help.New(),
		showHelp:      false,
		lastUpdate:    time.Now(),
	}
	
	// Initialize components
	m.taskInput = textarea.New()
	m.taskInput.Placeholder = "Enter task description..."
	m.taskInput.CharLimit = 500
	m.taskInput.SetWidth(60)
	m.taskInput.SetHeight(3)
	
	// Initialize lists
	m.workflowList = list.New([]list.Item{}, workflowItemDelegate{}, 0, 0)
	m.workflowList.Title = "Workflows"
	m.workflowList.SetShowStatusBar(false)
	m.workflowList.SetFilteringEnabled(false)
	
	m.agentList = list.New([]list.Item{}, agentItemDelegate{}, 0, 0)
	m.agentList.Title = "Agents"
	m.agentList.SetShowStatusBar(false)
	
	// Load initial data
	m.agents = m.registry.ListAll()
	m.updateAgentList()
	
	return m
}

// Init initializes the model
func (m *Model) Init() tea.Cmd {
	return tea.Batch(
		tickCmd(),
		m.loadWorkflows(),
		textarea.Blink,
	)
}

// Update handles messages
func (m *Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	var cmds []tea.Cmd
	
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
		
		if !m.ready {
			m.viewport = viewport.New(msg.Width, msg.Height-7)
			m.viewport.HighPerformanceRendering = false
			m.messageLog = viewport.New(msg.Width/2, msg.Height/2)
			m.ready = true
		} else {
			m.viewport.Width = msg.Width
			m.viewport.Height = msg.Height - 7
		}
		
		// Update list sizes
		m.workflowList.SetSize(msg.Width/3, msg.Height-10)
		m.agentList.SetSize(msg.Width/3, msg.Height-10)
		
	case tea.KeyMsg:
		switch {
		case key.Matches(msg, keys.Quit):
			return m, tea.Quit
			
		case key.Matches(msg, keys.Tab):
			m.currentView = viewMode((int(m.currentView) + 1) % 5)
			
		case key.Matches(msg, keys.Help):
			m.showHelp = !m.showHelp
			
		case key.Matches(msg, keys.Refresh):
			cmds = append(cmds, m.loadWorkflows())
			
		case key.Matches(msg, keys.NewTask):
			m.currentView = viewDashboard
			m.taskInput.Focus()
			
		case msg.String() >= "1" && msg.String() <= "5":
			m.currentView = viewMode(msg.String()[0] - '1')
			
		case key.Matches(msg, keys.Enter):
			if m.currentView == viewDashboard && m.taskInput.Focused() {
				cmds = append(cmds, m.proposeWorkflow())
			}
		}
		
	case tickMsg:
		m.lastUpdate = time.Now()
		cmds = append(cmds, tickCmd())
		cmds = append(cmds, m.loadWorkflows())
		
	case workflowsMsg:
		m.workflows = msg
		m.updateWorkflowList()
		
	case messagesMsg:
		m.messages = msg
		m.updateMessageLog()
		
	case sessionsMsg:
		m.sessions = msg
	}
	
	// Update sub-components based on current view
	switch m.currentView {
	case viewWorkflows:
		newList, cmd := m.workflowList.Update(msg)
		m.workflowList = newList
		cmds = append(cmds, cmd)
		
	case viewAgents:
		newList, cmd := m.agentList.Update(msg)
		m.agentList = newList
		cmds = append(cmds, cmd)
		
	case viewMessages:
		m.messageLog, _ = m.messageLog.Update(msg)
		
	case viewDashboard:
		if m.taskInput.Focused() {
			newInput, cmd := m.taskInput.Update(msg)
			m.taskInput = newInput
			cmds = append(cmds, cmd)
		}
		
	default:
		m.viewport, _ = m.viewport.Update(msg)
	}
	
	return m, tea.Batch(cmds...)
}

// View renders the UI
func (m *Model) View() string {
	if !m.ready {
		return "\n  Initializing..."
	}
	
	// Header
	header := m.renderHeader()
	
	// Main content based on current view
	var content string
	switch m.currentView {
	case viewDashboard:
		content = m.renderDashboard()
	case viewWorkflows:
		content = m.renderWorkflows()
	case viewAgents:
		content = m.renderAgents()
	case viewMessages:
		content = m.renderMessages()
	case viewSessions:
		content = m.renderSessions()
	}
	
	// Footer
	footer := m.renderFooter()
	
	return lipgloss.JoinVertical(lipgloss.Left, header, content, footer)
}

// Render methods
func (m *Model) renderHeader() string {
	titleStyle := lipgloss.NewStyle().
		Bold(true).
		Foreground(lipgloss.Color("86")).
		Background(lipgloss.Color("235")).
		Padding(0, 2)
	
	tabStyle := lipgloss.NewStyle().
		Padding(0, 2)
	
	activeTabStyle := tabStyle.Copy().
		Bold(true).
		Foreground(lipgloss.Color("86")).
		Underline(true)
	
	tabs := []string{"Dashboard", "Workflows", "Agents", "Messages", "Sessions"}
	var tabViews []string
	
	for i, tab := range tabs {
		style := tabStyle
		if viewMode(i) == m.currentView {
			style = activeTabStyle
		}
		tabViews = append(tabViews, style.Render(fmt.Sprintf("[%d] %s", i+1, tab)))
	}
	
	title := titleStyle.Render("🤖 Orchestrator TUI")
	tabBar := lipgloss.JoinHorizontal(lipgloss.Top, tabViews...)
	
	return lipgloss.JoinVertical(lipgloss.Left, title, tabBar, strings.Repeat("─", m.width))
}

func (m *Model) renderDashboard() string {
	dashStyle := lipgloss.NewStyle().
		Width(m.width).
		Height(m.height - 7).
		Padding(1)
	
	// Statistics panel
	statsStyle := lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(lipgloss.Color("86")).
		Padding(1).
		Width(m.width/3 - 4)
	
	stats := fmt.Sprintf(
		"📊 Statistics\n\n"+
		"Workflows: %d\n"+
		"Active Sessions: %d\n"+
		"Messages: %d\n"+
		"Agents Available: %d\n"+
		"Last Update: %s",
		len(m.workflows),
		len(m.sessions),
		len(m.messages),
		len(m.agents),
		m.lastUpdate.Format("15:04:05"),
	)
	
	// Task input panel
	inputStyle := lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(lipgloss.Color("86")).
		Padding(1).
		Width(m.width*2/3 - 4)
	
	taskPanel := fmt.Sprintf(
		"📝 New Task\n\n%s\n\nPress Enter to propose workflow",
		m.taskInput.View(),
	)
	
	// Recent workflows panel
	recentStyle := lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(lipgloss.Color("86")).
		Padding(1).
		Width(m.width - 4).
		Height(m.height/3)
	
	var recentWorkflows []string
	for i, wf := range m.workflows {
		if i >= 5 {
			break
		}
		status := "⏳"
		if wf.Status == "completed" {
			status = "✅"
		} else if wf.Status == "failed" {
			status = "❌"
		} else if wf.Status == "executing" {
			status = "🔄"
		}
		recentWorkflows = append(recentWorkflows, fmt.Sprintf("%s %s - %s", status, wf.Name, wf.Description))
	}
	
	recent := fmt.Sprintf(
		"🕐 Recent Workflows\n\n%s",
		strings.Join(recentWorkflows, "\n"),
	)
	
	topRow := lipgloss.JoinHorizontal(lipgloss.Top, 
		statsStyle.Render(stats),
		"  ",
		inputStyle.Render(taskPanel),
	)
	
	return dashStyle.Render(lipgloss.JoinVertical(lipgloss.Left,
		topRow,
		recentStyle.Render(recent),
	))
}

func (m *Model) renderWorkflows() string {
	return m.workflowList.View()
}

func (m *Model) renderAgents() string {
	return m.agentList.View()
}

func (m *Model) renderMessages() string {
	if len(m.messages) == 0 {
		return "No messages yet..."
	}
	
	msgStyle := lipgloss.NewStyle().
		Width(m.width).
		Height(m.height - 7).
		Padding(1)
	
	var messages []string
	for _, msg := range m.messages {
		msgLine := fmt.Sprintf(
			"[%s] %s → %s: %s",
			msg.Timestamp.Format("15:04:05"),
			msg.Sender,
			msg.Receiver,
			msg.Type,
		)
		messages = append(messages, msgLine)
	}
	
	return msgStyle.Render(strings.Join(messages, "\n"))
}

func (m *Model) renderSessions() string {
	sessionStyle := lipgloss.NewStyle().
		Width(m.width).
		Height(m.height - 7).
		Padding(1)
	
	if len(m.sessions) == 0 {
		return sessionStyle.Render("No active sessions")
	}
	
	var sessions []string
	for _, s := range m.sessions {
		status := "🔄"
		if s.Status == "completed" {
			status = "✅"
		} else if s.Status == "failed" {
			status = "❌"
		}
		
		sessions = append(sessions, fmt.Sprintf(
			"%s %s | Agent: %s | Duration: %s",
			status,
			s.ID[:8],
			s.AgentType,
			s.Duration.Round(time.Second),
		))
	}
	
	return sessionStyle.Render(strings.Join(sessions, "\n"))
}

func (m *Model) renderFooter() string {
	footerStyle := lipgloss.NewStyle().
		Foreground(lipgloss.Color("241")).
		Padding(0, 1)
	
	helpText := "? help • q quit • r refresh • n new task • tab switch view"
	if m.showHelp {
		helpText = m.help.View(keys)
	}
	
	return footerStyle.Render(helpText)
}

// Helper methods
func (m *Model) updateWorkflowList() {
	items := make([]list.Item, len(m.workflows))
	for i, wf := range m.workflows {
		items[i] = workflowItem{workflow: wf}
	}
	m.workflowList.SetItems(items)
}

func (m *Model) updateAgentList() {
	items := make([]list.Item, len(m.agents))
	for i, agent := range m.agents {
		items[i] = agentItem{agent: agent}
	}
	m.agentList.SetItems(items)
}

func (m *Model) updateMessageLog() {
	var content []string
	for _, msg := range m.messages {
		content = append(content, fmt.Sprintf(
			"[%s] %s → %s: %s",
			msg.Timestamp.Format("15:04:05"),
			msg.Sender,
			msg.Receiver,
			msg.Type,
		))
	}
	m.messageLog.SetContent(strings.Join(content, "\n"))
}

// Commands
func tickCmd() tea.Cmd {
	return tea.Tick(5*time.Second, func(t time.Time) tea.Msg {
		return tickMsg(t)
	})
}

func (m *Model) loadWorkflows() tea.Cmd {
	return func() tea.Msg {
		workflows := m.orchestrator.ListWorkflows()
		return workflowsMsg(workflows)
	}
}

func (m *Model) proposeWorkflow() tea.Cmd {
	return func() tea.Msg {
		task := m.taskInput.Value()
		if task == "" {
			return nil
		}
		
		workflow, err := m.orchestrator.ProposeWorkflow(task)
		if err != nil {
			return nil
		}
		
		// Execute the workflow
		go m.orchestrator.ExecuteWorkflow(workflow.ID, map[string]interface{}{
			"task": task,
		})
		
		m.taskInput.Reset()
		return workflowsMsg(m.orchestrator.ListWorkflows())
	}
}