package broker

import (
	"encoding/json"
	"fmt"
	"sync"
	"time"

	"github.com/google/uuid"
)

// MessageType represents the type of inter-agent message
type MessageType string

const (
	MessageTypeRequest      MessageType = "request"
	MessageTypeResponse     MessageType = "response"
	MessageTypeNotification MessageType = "notification"
	MessageTypeError        MessageType = "error"
	MessageTypeStatus       MessageType = "status"
	MessageTypeResult       MessageType = "result"
)

// Message represents a message between agents
type Message struct {
	ID            string                 `json:"id"`
	Sender        string                 `json:"sender"`
	Receiver      string                 `json:"receiver"` // Empty for broadcast
	Type          MessageType            `json:"type"`
	Content       map[string]interface{} `json:"content"`
	Timestamp     time.Time              `json:"timestamp"`
	CorrelationID string                 `json:"correlation_id,omitempty"`
	ReplyTo       string                 `json:"reply_to,omitempty"`
}

// Subscription represents a message subscription
type Subscription struct {
	ID       string
	Filter   func(*Message) bool
	Channel  chan *Message
	AgentID  string
}

// Broker handles inter-agent message passing
type Broker struct {
	mu            sync.RWMutex
	messages      []Message
	subscriptions map[string]*Subscription
	channels      map[string]chan *Message // agent_id -> channel
	maxHistory    int
	running       bool
	stopCh        chan struct{}
}

// NewBroker creates a new message broker
func NewBroker(maxHistory int) *Broker {
	return &Broker{
		messages:      make([]Message, 0, maxHistory),
		subscriptions: make(map[string]*Subscription),
		channels:      make(map[string]chan *Message),
		maxHistory:    maxHistory,
		stopCh:        make(chan struct{}),
	}
}

// Start starts the broker
func (b *Broker) Start() {
	b.mu.Lock()
	b.running = true
	b.mu.Unlock()
}

// Stop stops the broker
func (b *Broker) Stop() {
	b.mu.Lock()
	b.running = false
	close(b.stopCh)
	
	// Close all channels
	for _, ch := range b.channels {
		close(ch)
	}
	b.mu.Unlock()
}

// RegisterAgent registers an agent with the broker
func (b *Broker) RegisterAgent(agentID string) chan *Message {
	b.mu.Lock()
	defer b.mu.Unlock()

	ch := make(chan *Message, 100)
	b.channels[agentID] = ch
	return ch
}

// UnregisterAgent unregisters an agent
func (b *Broker) UnregisterAgent(agentID string) {
	b.mu.Lock()
	defer b.mu.Unlock()

	if ch, exists := b.channels[agentID]; exists {
		close(ch)
		delete(b.channels, agentID)
	}

	// Remove subscriptions
	for id, sub := range b.subscriptions {
		if sub.AgentID == agentID {
			delete(b.subscriptions, id)
		}
	}
}

// Send sends a message
func (b *Broker) Send(msg *Message) error {
	if !b.running {
		return fmt.Errorf("broker is not running")
	}

	// Set defaults
	if msg.ID == "" {
		msg.ID = uuid.New().String()
	}
	if msg.Timestamp.IsZero() {
		msg.Timestamp = time.Now()
	}

	b.mu.Lock()
	defer b.mu.Unlock()

	// Store message in history
	b.messages = append(b.messages, *msg)
	if len(b.messages) > b.maxHistory {
		b.messages = b.messages[1:]
	}

	// Route message
	if msg.Receiver != "" {
		// Direct message
		if ch, exists := b.channels[msg.Receiver]; exists {
			select {
			case ch <- msg:
			default:
				return fmt.Errorf("channel full for agent %s", msg.Receiver)
			}
		}
	} else {
		// Broadcast
		for agentID, ch := range b.channels {
			if agentID != msg.Sender {
				select {
				case ch <- msg:
				default:
					// Channel full, skip
				}
			}
		}
	}

	// Notify subscriptions
	for _, sub := range b.subscriptions {
		if sub.Filter(msg) {
			select {
			case sub.Channel <- msg:
			default:
				// Subscription channel full, skip
			}
		}
	}

	return nil
}

// Subscribe creates a subscription for messages matching a filter
func (b *Broker) Subscribe(agentID string, filter func(*Message) bool) (*Subscription, error) {
	b.mu.Lock()
	defer b.mu.Unlock()

	sub := &Subscription{
		ID:      uuid.New().String(),
		Filter:  filter,
		Channel: make(chan *Message, 100),
		AgentID: agentID,
	}

	b.subscriptions[sub.ID] = sub
	return sub, nil
}

// Unsubscribe removes a subscription
func (b *Broker) Unsubscribe(subID string) {
	b.mu.Lock()
	defer b.mu.Unlock()

	if sub, exists := b.subscriptions[subID]; exists {
		close(sub.Channel)
		delete(b.subscriptions, subID)
	}
}

// GetHistory returns message history
func (b *Broker) GetHistory(filter func(*Message) bool, limit int) []Message {
	b.mu.RLock()
	defer b.mu.RUnlock()

	result := make([]Message, 0)
	count := 0

	// Iterate from newest to oldest
	for i := len(b.messages) - 1; i >= 0 && count < limit; i-- {
		if filter == nil || filter(&b.messages[i]) {
			result = append(result, b.messages[i])
			count++
		}
	}

	// Reverse to get chronological order
	for i, j := 0, len(result)-1; i < j; i, j = i+1, j-1 {
		result[i], result[j] = result[j], result[i]
	}

	return result
}

// Request sends a request and waits for a response
func (b *Broker) Request(sender, receiver string, content map[string]interface{}, timeout time.Duration) (*Message, error) {
	requestID := uuid.New().String()
	
	// Subscribe to responses
	sub, err := b.Subscribe(sender, func(msg *Message) bool {
		return msg.Type == MessageTypeResponse && msg.ReplyTo == requestID
	})
	if err != nil {
		return nil, err
	}
	defer b.Unsubscribe(sub.ID)

	// Send request
	request := &Message{
		ID:       requestID,
		Sender:   sender,
		Receiver: receiver,
		Type:     MessageTypeRequest,
		Content:  content,
	}

	if err := b.Send(request); err != nil {
		return nil, err
	}

	// Wait for response
	select {
	case response := <-sub.Channel:
		return response, nil
	case <-time.After(timeout):
		return nil, fmt.Errorf("request timeout")
	}
}

// Reply sends a reply to a request
func (b *Broker) Reply(sender string, originalMsg *Message, content map[string]interface{}) error {
	reply := &Message{
		Sender:   sender,
		Receiver: originalMsg.Sender,
		Type:     MessageTypeResponse,
		Content:  content,
		ReplyTo:  originalMsg.ID,
	}

	return b.Send(reply)
}

// Broadcast sends a message to all agents
func (b *Broker) Broadcast(sender string, msgType MessageType, content map[string]interface{}) error {
	msg := &Message{
		Sender:  sender,
		Type:    msgType,
		Content: content,
	}

	return b.Send(msg)
}

// GetStats returns broker statistics
func (b *Broker) GetStats() map[string]interface{} {
	b.mu.RLock()
	defer b.mu.RUnlock()

	return map[string]interface{}{
		"running":          b.running,
		"message_count":    len(b.messages),
		"agent_count":      len(b.channels),
		"subscription_count": len(b.subscriptions),
	}
}

// MarshalJSON marshals a message to JSON
func (m *Message) MarshalJSON() ([]byte, error) {
	type Alias Message
	return json.Marshal(&struct {
		Timestamp string `json:"timestamp"`
		*Alias
	}{
		Timestamp: m.Timestamp.Format(time.RFC3339),
		Alias:     (*Alias)(m),
	})
}