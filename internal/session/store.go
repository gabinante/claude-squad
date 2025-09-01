package session

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/google/uuid"
	_ "github.com/mattn/go-sqlite3"
)

// State represents the complete state of an agent session
type State struct {
	SessionID        string                 `json:"session_id"`
	AgentType        string                 `json:"agent_type"`
	WorkflowID       string                 `json:"workflow_id"`
	Status           string                 `json:"status"`
	CreatedAt        time.Time              `json:"created_at"`
	UpdatedAt        time.Time              `json:"updated_at"`
	InputData        map[string]interface{} `json:"input_data"`
	OutputData       map[string]interface{} `json:"output_data"`
	InternalState    map[string]interface{} `json:"internal_state"`
	WorkingDirectory string                 `json:"working_directory"`
	CommandHistory   []string               `json:"command_history"`
	MessagesSent     []string               `json:"messages_sent"`
	MessagesReceived []string               `json:"messages_received"`
	CPUTime          float64                `json:"cpu_time"`
	MemoryUsage      float64                `json:"memory_usage"`
	APIcalls         int                    `json:"api_calls"`
	TokensUsed       int                    `json:"tokens_used"`
}

// Store manages persistent storage of session states
type Store struct {
	db    *sql.DB
	cache map[string]*State
}

// NewStore creates a new session store
func NewStore(dbPath string) (*Store, error) {
	// Create directory if it doesn't exist
	dir := filepath.Dir(dbPath)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return nil, fmt.Errorf("failed to create directory: %w", err)
	}

	db, err := sql.Open("sqlite3", dbPath)
	if err != nil {
		return nil, fmt.Errorf("failed to open database: %w", err)
	}

	store := &Store{
		db:    db,
		cache: make(map[string]*State),
	}

	if err := store.createTables(); err != nil {
		return nil, fmt.Errorf("failed to create tables: %w", err)
	}

	return store, nil
}

func (s *Store) createTables() error {
	schema := `
	CREATE TABLE IF NOT EXISTS sessions (
		session_id TEXT PRIMARY KEY,
		agent_type TEXT NOT NULL,
		workflow_id TEXT,
		status TEXT,
		created_at TIMESTAMP,
		updated_at TIMESTAMP,
		working_directory TEXT,
		cpu_time REAL DEFAULT 0,
		memory_usage REAL DEFAULT 0,
		api_calls INTEGER DEFAULT 0,
		tokens_used INTEGER DEFAULT 0
	);

	CREATE TABLE IF NOT EXISTS session_data (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		session_id TEXT,
		data_type TEXT,
		data_value TEXT,
		timestamp TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
		FOREIGN KEY (session_id) REFERENCES sessions(session_id)
	);

	CREATE TABLE IF NOT EXISTS session_messages (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		session_id TEXT,
		direction TEXT, -- 'sent' or 'received'
		message_id TEXT,
		content TEXT,
		timestamp TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
		FOREIGN KEY (session_id) REFERENCES sessions(session_id)
	);

	CREATE INDEX IF NOT EXISTS idx_sessions_workflow ON sessions(workflow_id);
	CREATE INDEX IF NOT EXISTS idx_sessions_status ON sessions(status);
	CREATE INDEX IF NOT EXISTS idx_session_data_session ON session_data(session_id);
	CREATE INDEX IF NOT EXISTS idx_session_messages_session ON session_messages(session_id);
	`

	_, err := s.db.Exec(schema)
	return err
}

// CreateSession creates a new session
func (s *Store) CreateSession(agentType, workflowID string, inputData map[string]interface{}) (*State, error) {
	session := &State{
		SessionID:        uuid.New().String(),
		AgentType:        agentType,
		WorkflowID:       workflowID,
		Status:           "initialized",
		CreatedAt:        time.Now(),
		UpdatedAt:        time.Now(),
		InputData:        inputData,
		OutputData:       make(map[string]interface{}),
		InternalState:    make(map[string]interface{}),
		WorkingDirectory: ".",
		CommandHistory:   []string{},
		MessagesSent:     []string{},
		MessagesReceived: []string{},
	}

	// Insert into database
	_, err := s.db.Exec(`
		INSERT INTO sessions (session_id, agent_type, workflow_id, status, 
			created_at, updated_at, working_directory, cpu_time, memory_usage, 
			api_calls, tokens_used)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		session.SessionID, session.AgentType, session.WorkflowID, session.Status,
		session.CreatedAt, session.UpdatedAt, session.WorkingDirectory,
		session.CPUTime, session.MemoryUsage, session.APIcalls, session.TokensUsed)

	if err != nil {
		return nil, fmt.Errorf("failed to create session: %w", err)
	}

	// Store data
	if err := s.storeSessionData(session.SessionID, "input_data", inputData); err != nil {
		return nil, err
	}

	// Cache
	s.cache[session.SessionID] = session

	return session, nil
}

// UpdateSession updates an existing session
func (s *Store) UpdateSession(sessionID string, updates map[string]interface{}) error {
	session, err := s.GetSession(sessionID)
	if err != nil {
		return err
	}

	// Apply updates
	if status, ok := updates["status"].(string); ok {
		session.Status = status
	}
	if outputData, ok := updates["output_data"].(map[string]interface{}); ok {
		session.OutputData = outputData
	}
	if internalState, ok := updates["internal_state"].(map[string]interface{}); ok {
		session.InternalState = internalState
	}
	if cpuTime, ok := updates["cpu_time"].(float64); ok {
		session.CPUTime = cpuTime
	}
	if memoryUsage, ok := updates["memory_usage"].(float64); ok {
		session.MemoryUsage = memoryUsage
	}

	session.UpdatedAt = time.Now()

	// Update database
	_, err = s.db.Exec(`
		UPDATE sessions SET status = ?, updated_at = ?, cpu_time = ?, 
			memory_usage = ?, api_calls = ?, tokens_used = ?
		WHERE session_id = ?`,
		session.Status, session.UpdatedAt, session.CPUTime,
		session.MemoryUsage, session.APIcalls, session.TokensUsed,
		sessionID)

	if err != nil {
		return fmt.Errorf("failed to update session: %w", err)
	}

	// Update data
	if session.OutputData != nil {
		if err := s.storeSessionData(sessionID, "output_data", session.OutputData); err != nil {
			return err
		}
	}
	if session.InternalState != nil {
		if err := s.storeSessionData(sessionID, "internal_state", session.InternalState); err != nil {
			return err
		}
	}

	// Update cache
	s.cache[sessionID] = session

	return nil
}

// GetSession retrieves a session
func (s *Store) GetSession(sessionID string) (*State, error) {
	// Check cache first
	if session, exists := s.cache[sessionID]; exists {
		return session, nil
	}

	// Load from database
	var session State
	err := s.db.QueryRow(`
		SELECT session_id, agent_type, workflow_id, status, created_at, 
			updated_at, working_directory, cpu_time, memory_usage, 
			api_calls, tokens_used
		FROM sessions WHERE session_id = ?`, sessionID).Scan(
		&session.SessionID, &session.AgentType, &session.WorkflowID,
		&session.Status, &session.CreatedAt, &session.UpdatedAt,
		&session.WorkingDirectory, &session.CPUTime, &session.MemoryUsage,
		&session.APIcalls, &session.TokensUsed)

	if err != nil {
		return nil, fmt.Errorf("session not found: %w", err)
	}

	// Load data
	session.InputData = s.loadSessionData(sessionID, "input_data")
	session.OutputData = s.loadSessionData(sessionID, "output_data")
	session.InternalState = s.loadSessionData(sessionID, "internal_state")

	// Load messages
	session.MessagesSent = s.loadMessages(sessionID, "sent")
	session.MessagesReceived = s.loadMessages(sessionID, "received")

	// Cache
	s.cache[sessionID] = &session

	return &session, nil
}

// RecordMessage records a message sent or received by a session
func (s *Store) RecordMessage(sessionID, messageID, direction, content string) error {
	_, err := s.db.Exec(`
		INSERT INTO session_messages (session_id, direction, message_id, content)
		VALUES (?, ?, ?, ?)`,
		sessionID, direction, messageID, content)

	if err != nil {
		return fmt.Errorf("failed to record message: %w", err)
	}

	// Update cache
	if session, exists := s.cache[sessionID]; exists {
		if direction == "sent" {
			session.MessagesSent = append(session.MessagesSent, messageID)
		} else {
			session.MessagesReceived = append(session.MessagesReceived, messageID)
		}
	}

	return nil
}

// ListSessions lists all sessions with optional filters
func (s *Store) ListSessions(workflowID, status string) ([]*State, error) {
	query := "SELECT session_id FROM sessions WHERE 1=1"
	args := []interface{}{}

	if workflowID != "" {
		query += " AND workflow_id = ?"
		args = append(args, workflowID)
	}
	if status != "" {
		query += " AND status = ?"
		args = append(args, status)
	}

	query += " ORDER BY updated_at DESC"

	rows, err := s.db.Query(query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var sessions []*State
	for rows.Next() {
		var sessionID string
		if err := rows.Scan(&sessionID); err != nil {
			continue
		}
		if session, err := s.GetSession(sessionID); err == nil {
			sessions = append(sessions, session)
		}
	}

	return sessions, nil
}

func (s *Store) storeSessionData(sessionID, dataType string, data map[string]interface{}) error {
	dataJSON, err := json.Marshal(data)
	if err != nil {
		return err
	}

	_, err = s.db.Exec(`
		INSERT OR REPLACE INTO session_data (session_id, data_type, data_value)
		VALUES (?, ?, ?)`,
		sessionID, dataType, string(dataJSON))

	return err
}

func (s *Store) loadSessionData(sessionID, dataType string) map[string]interface{} {
	var dataJSON string
	err := s.db.QueryRow(`
		SELECT data_value FROM session_data 
		WHERE session_id = ? AND data_type = ?
		ORDER BY timestamp DESC LIMIT 1`,
		sessionID, dataType).Scan(&dataJSON)

	if err != nil {
		return make(map[string]interface{})
	}

	var data map[string]interface{}
	json.Unmarshal([]byte(dataJSON), &data)
	return data
}

func (s *Store) loadMessages(sessionID, direction string) []string {
	rows, err := s.db.Query(`
		SELECT message_id FROM session_messages
		WHERE session_id = ? AND direction = ?
		ORDER BY timestamp`,
		sessionID, direction)

	if err != nil {
		return []string{}
	}
	defer rows.Close()

	var messages []string
	for rows.Next() {
		var messageID string
		if err := rows.Scan(&messageID); err == nil {
			messages = append(messages, messageID)
		}
	}

	return messages
}

// Close closes the database connection
func (s *Store) Close() error {
	return s.db.Close()
}