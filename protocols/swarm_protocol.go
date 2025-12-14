package protocols

import (
	"encoding/json"
	"time"
)

// SWARM Protocol - Structured Workspace for Agent Relay Messaging
// Code Name: SWARM (because Uncle Leo approves)
//
// Efficient JSON-based protocol for inter-agent communication
// Optimized for clarity, debuggability, and token efficiency

// MessageType defines the type of message being sent
type MessageType string

const (
	// Task Management
	TaskAssign   MessageType = "TASK_ASSIGN"   // Coordinator → Agent
	TaskAccept   MessageType = "TASK_ACCEPT"   // Agent → Coordinator
	TaskComplete MessageType = "TASK_COMPLETE" // Agent → Coordinator
	TaskError    MessageType = "TASK_ERROR"    // Agent → Coordinator

	// Information Exchange
	InfoRequest  MessageType = "INFO_REQUEST"  // Agent → Agent
	InfoResponse MessageType = "INFO_RESPONSE" // Agent → Agent
	InfoBroadcast MessageType = "INFO_BROADCAST" // Agent → All

	// Code Review
	ReviewRequest  MessageType = "REVIEW_REQUEST"  // Coder → Reviewer
	ReviewComplete MessageType = "REVIEW_COMPLETE" // Reviewer → Coder
	ReviewIssues   MessageType = "REVIEW_ISSUES"   // Reviewer → Coder

	// Testing
	TestRequest  MessageType = "TEST_REQUEST"  // Coder → Tester
	TestResults  MessageType = "TEST_RESULTS"  // Tester → Coder
	TestPassed   MessageType = "TEST_PASSED"   // Tester → Coordinator
	TestFailed   MessageType = "TEST_FAILED"   // Tester → Coordinator

	// System
	SystemReady   MessageType = "SYSTEM_READY"   // Agent → Coordinator
	SystemShutdown MessageType = "SYSTEM_SHUTDOWN" // Coordinator → All
)

// AgentRole defines specialized agent types
type AgentRole string

const (
	RoleCoordinator AgentRole = "COORDINATOR"
	RoleResearcher  AgentRole = "RESEARCHER"
	RoleArchitect   AgentRole = "ARCHITECT"
	RoleCoder       AgentRole = "CODER"
	RoleReviewer    AgentRole = "REVIEWER"
	RoleTester      AgentRole = "TESTER"
)

// Priority levels for message processing
type Priority int

const (
	PriorityLow    Priority = 1
	PriorityNormal Priority = 5
	PriorityHigh   Priority = 8
	PriorityCritical Priority = 10
)

// Message is the core communication unit in the SWARM protocol
type Message struct {
	// Identity
	ID        string      `json:"id"`         // Unique message ID
	From      AgentRole   `json:"from"`       // Sender agent role
	To        AgentRole   `json:"to"`         // Recipient agent role (or "ALL")
	Type      MessageType `json:"type"`       // Message type
	Timestamp time.Time   `json:"timestamp"`  // When message was created

	// Content
	Subject string                 `json:"subject"`           // Brief description
	Payload map[string]interface{} `json:"payload"`           // Flexible data payload

	// Metadata
	Priority     Priority `json:"priority"`      // Message priority
	ReplyTo      string   `json:"reply_to,omitempty"`      // ID of message being replied to
	ThreadID     string   `json:"thread_id,omitempty"`     // Conversation thread ID
	ProjectID    string   `json:"project_id,omitempty"`    // Associated project
}

// MessageBus handles message routing and logging
type MessageBus struct {
	Messages []Message `json:"messages"`
	Stats    Stats     `json:"stats"`
}

// Stats tracks swarm communication statistics
type Stats struct {
	TotalMessages     int                    `json:"total_messages"`
	MessagesByType    map[MessageType]int    `json:"messages_by_type"`
	MessagesByAgent   map[AgentRole]int      `json:"messages_by_agent"`
	AverageResponseTime float64              `json:"avg_response_time_ms"`
	ProjectsCompleted int                    `json:"projects_completed"`
}

// NewMessage creates a new message with defaults
func NewMessage(from, to AgentRole, msgType MessageType, subject string) *Message {
	return &Message{
		ID:        generateID(),
		From:      from,
		To:        to,
		Type:      msgType,
		Timestamp: time.Now(),
		Subject:   subject,
		Payload:   make(map[string]interface{}),
		Priority:  PriorityNormal,
	}
}

// ToJSON serializes message to JSON
func (m *Message) ToJSON() (string, error) {
	data, err := json.MarshalIndent(m, "", "  ")
	if err != nil {
		return "", err
	}
	return string(data), nil
}

// FromJSON deserializes message from JSON
func FromJSON(data string) (*Message, error) {
	var msg Message
	err := json.Unmarshal([]byte(data), &msg)
	if err != nil {
		return nil, err
	}
	return &msg, nil
}

// generateID creates a unique message ID
func generateID() string {
	return time.Now().Format("20060102-150405.000000")
}

// Common payload keys for consistency
const (
	PayloadTask        = "task"
	PayloadCode        = "code"
	PayloadFilePath    = "file_path"
	PayloadError       = "error"
	PayloadResult      = "result"
	PayloadIssues      = "issues"
	PayloadTestsPassed = "tests_passed"
	PayloadTestsFailed = "tests_failed"
	PayloadRequirements = "requirements"
	PayloadArchitecture = "architecture"
)

// Example Usage:
//
// Creating a task assignment:
// msg := NewMessage(RoleCoordinator, RoleCoder, TaskAssign, "Implement hello world")
// msg.Payload[PayloadTask] = "Create a hello_world.go file"
// msg.Payload[PayloadRequirements] = []string{"Must print 'Hello, Swarm!'", "Must be in Go"}
// msg.Priority = PriorityHigh
//
// Serializing to JSON:
// jsonStr, _ := msg.ToJSON()
//
// Deserializing from JSON:
// msg, _ := FromJSON(jsonStr)
