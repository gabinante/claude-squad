package config

import (
	"os"
	"path/filepath"

	"github.com/spf13/viper"
)

// Config holds application configuration
type Config struct {
	AWS struct {
		Region    string `mapstructure:"region"`
		Profile   string `mapstructure:"profile"`
		AccessKey string `mapstructure:"access_key"`
		SecretKey string `mapstructure:"secret_key"`
	} `mapstructure:"aws"`

	Database struct {
		Path string `mapstructure:"path"`
	} `mapstructure:"database"`

	Orchestrator struct {
		MaxAgents       int `mapstructure:"max_agents"`
		MessageHistory  int `mapstructure:"message_history"`
		SessionTimeout  int `mapstructure:"session_timeout"`
	} `mapstructure:"orchestrator"`

	ClaudeCode struct {
		Path           string `mapstructure:"path"`
		MaxConcurrent  int    `mapstructure:"max_concurrent"`
		DefaultTimeout int    `mapstructure:"default_timeout"`
	} `mapstructure:"claude_code"`
}

var cfg *Config

// Init initializes the configuration
func Init() {
	viper.SetConfigName("config")
	viper.SetConfigType("yaml")
	
	// Add config paths
	viper.AddConfigPath(".")
	viper.AddConfigPath("$HOME/.orchestrator")
	viper.AddConfigPath("/etc/orchestrator")

	// Set defaults
	viper.SetDefault("aws.region", "us-east-1")
	viper.SetDefault("database.path", filepath.Join(os.Getenv("HOME"), ".orchestrator", "orchestrator.db"))
	viper.SetDefault("orchestrator.max_agents", 10)
	viper.SetDefault("orchestrator.message_history", 1000)
	viper.SetDefault("orchestrator.session_timeout", 3600)
	viper.SetDefault("claude_code.path", "claude-code")
	viper.SetDefault("claude_code.max_concurrent", 3)
	viper.SetDefault("claude_code.default_timeout", 300)

	// Environment variables
	viper.SetEnvPrefix("ORCHESTRATOR")
	viper.AutomaticEnv()

	// Read config
	if err := viper.ReadInConfig(); err != nil {
		// Config file not found, use defaults
	}

	cfg = &Config{}
	viper.Unmarshal(cfg)
}

// Get returns the configuration
func Get() *Config {
	if cfg == nil {
		Init()
	}
	return cfg
}

// Save saves the configuration to file
func Save() error {
	configPath := filepath.Join(os.Getenv("HOME"), ".orchestrator", "config.yaml")
	os.MkdirAll(filepath.Dir(configPath), 0755)
	return viper.WriteConfigAs(configPath)
}