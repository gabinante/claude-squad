package main

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
	"github.com/srdev/orchestrator/cmd"
	"github.com/srdev/orchestrator/internal/config"
)

var (
	Version   = "1.0.0"
	BuildTime = "unknown"
	GitCommit = "unknown"
)

func main() {
	var rootCmd = &cobra.Command{
		Use:   "orchestrator",
		Short: "Multi-agent orchestrator for Claude Code instances",
		Long: `Orchestrator is a local tool that manages multiple Claude Code instances
as specialized agents to accomplish complex software engineering tasks.

It provides:
- Agent team composition based on task requirements
- Local session state management with SQLite
- Inter-agent message passing
- Beautiful TUI dashboard for monitoring
- Easy binary distribution for macOS`,
		Version: fmt.Sprintf("%s (built %s, commit %s)", Version, BuildTime, GitCommit),
	}

	// Global flags
	rootCmd.PersistentFlags().StringP("config", "c", "", "config file (default: ~/.orchestrator/config.yaml)")
	rootCmd.PersistentFlags().StringP("db", "d", "", "database path (default: ~/.orchestrator/orchestrator.db)")
	rootCmd.PersistentFlags().StringP("region", "r", "us-east-1", "AWS region for Bedrock")
	rootCmd.PersistentFlags().BoolP("verbose", "v", false, "verbose output")

	// Add subcommands
	rootCmd.AddCommand(cmd.NewTUICommand())
	rootCmd.AddCommand(cmd.NewAgentCommand())
	rootCmd.AddCommand(cmd.NewWorkflowCommand())
	rootCmd.AddCommand(cmd.NewSessionCommand())
	rootCmd.AddCommand(cmd.NewConfigCommand())

	// Initialize config
	config.Init()

	if err := rootCmd.Execute(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}