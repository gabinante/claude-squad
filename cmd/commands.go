package cmd

import (
	"fmt"
	"log"
	"os"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/spf13/cobra"
	"github.com/srdev/orchestrator/internal/config"
	"github.com/srdev/orchestrator/internal/orchestrator"
	"github.com/srdev/orchestrator/internal/tui"
)

// NewTUICommand creates the TUI command
func NewTUICommand() *cobra.Command {
	return &cobra.Command{
		Use:   "tui",
		Short: "Start the TUI dashboard",
		Long:  "Launch the interactive terminal user interface for monitoring and controlling agent workflows",
		Run: func(cmd *cobra.Command, args []string) {
			// Get configuration
			cfg := config.Get()
			
			// Create orchestrator
			orchConfig := &orchestrator.Config{
				Region:         cfg.AWS.Region,
				DBPath:         cfg.Database.Path,
				MaxAgents:      cfg.Orchestrator.MaxAgents,
				MessageHistory: cfg.Orchestrator.MessageHistory,
			}
			
			orch, err := orchestrator.New(orchConfig)
			if err != nil {
				log.Fatalf("Failed to create orchestrator: %v", err)
			}
			
			// Start orchestrator
			if err := orch.Start(); err != nil {
				log.Fatalf("Failed to start orchestrator: %v", err)
			}
			defer orch.Stop()
			
			// Create and run TUI
			model := tui.NewModel(orch)
			p := tea.NewProgram(model, tea.WithAltScreen())
			
			if _, err := p.Run(); err != nil {
				log.Fatalf("Failed to run TUI: %v", err)
			}
		},
	}
}

// NewAgentCommand creates the agent management command
func NewAgentCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "agent",
		Short: "Manage agents",
		Long:  "Commands for managing and inspecting agent templates",
	}

	cmd.AddCommand(&cobra.Command{
		Use:   "list",
		Short: "List all available agents",
		Run: func(cmd *cobra.Command, args []string) {
			// TODO: List agents from registry
			fmt.Println("Available agents:")
			fmt.Println("- tester: Test Engineer")
			fmt.Println("- documenter: Documentation Specialist")
			fmt.Println("- developer: Feature Developer")
			fmt.Println("- reviewer: Code Reviewer")
			fmt.Println("- architect: System Architect")
		},
	})

	return cmd
}

// NewWorkflowCommand creates the workflow command
func NewWorkflowCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "workflow",
		Short: "Manage workflows",
		Long:  "Commands for creating and managing agent workflows",
	}

	cmd.AddCommand(&cobra.Command{
		Use:   "propose [task description]",
		Short: "Propose a workflow for a task",
		Args:  cobra.MinimumNArgs(1),
		Run: func(cmd *cobra.Command, args []string) {
			// TODO: Implement workflow proposal
			fmt.Printf("Proposing workflow for: %s\n", args[0])
		},
	})

	cmd.AddCommand(&cobra.Command{
		Use:   "list",
		Short: "List all workflows",
		Run: func(cmd *cobra.Command, args []string) {
			// TODO: List workflows
			fmt.Println("No workflows found")
		},
	})

	return cmd
}

// NewSessionCommand creates the session command
func NewSessionCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "session",
		Short: "Manage sessions",
		Long:  "Commands for managing agent sessions and viewing session state",
	}

	cmd.AddCommand(&cobra.Command{
		Use:   "list",
		Short: "List all sessions",
		Run: func(cmd *cobra.Command, args []string) {
			// TODO: List sessions
			fmt.Println("No active sessions")
		},
	})

	return cmd
}

// NewConfigCommand creates the config command
func NewConfigCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "config",
		Short: "Manage configuration",
		Long:  "Commands for managing orchestrator configuration",
	}

	cmd.AddCommand(&cobra.Command{
		Use:   "init",
		Short: "Initialize configuration",
		Run: func(cmd *cobra.Command, args []string) {
			configPath := os.ExpandEnv("$HOME/.orchestrator/config.yaml")
			fmt.Printf("Creating configuration at %s\n", configPath)
			// TODO: Create default config
		},
	})

	return cmd
}