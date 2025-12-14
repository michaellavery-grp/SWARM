package agents

import (
	"fmt"
	"time"

	"github.com/michaellavery/ai-agent-swarm/protocols"
)

// Agent is the base interface all swarm agents implement
type Agent interface {
	GetRole() protocols.AgentRole
	GetName() string
	ProcessMessage(msg *protocols.Message) (*protocols.Message, error)
	Start() error
	Stop() error
}

// BaseAgent provides common functionality for all agents
type BaseAgent struct {
	Role      protocols.AgentRole
	Name      string
	Active    bool
	MessageBus chan *protocols.Message
	Inbox     []*protocols.Message
	Outbox    []*protocols.Message
}

// NewBaseAgent creates a new base agent
func NewBaseAgent(role protocols.AgentRole, name string) *BaseAgent {
	return &BaseAgent{
		Role:      role,
		Name:      name,
		Active:    false,
		MessageBus: make(chan *protocols.Message, 100),
		Inbox:     make([]*protocols.Message, 0),
		Outbox:    make([]*protocols.Message, 0),
	}
}

// GetRole returns the agent's role
func (a *BaseAgent) GetRole() protocols.AgentRole {
	return a.Role
}

// GetName returns the agent's name
func (a *BaseAgent) GetName() string {
	return a.Name
}

// SendMessage creates and queues a message
func (a *BaseAgent) SendMessage(to protocols.AgentRole, msgType protocols.MessageType, subject string, payload map[string]interface{}) *protocols.Message {
	msg := protocols.NewMessage(a.Role, to, msgType, subject)
	msg.Payload = payload
	a.Outbox = append(a.Outbox, msg)
	return msg
}

// LogActivity logs agent activity
func (a *BaseAgent) LogActivity(activity string) {
	timestamp := time.Now().Format("15:04:05.000")
	fmt.Printf("[%s] %s (%s): %s\n", timestamp, a.Name, a.Role, activity)
}

// CoordinatorAgent orchestrates the swarm
type CoordinatorAgent struct {
	*BaseAgent
	Project     string
	TaskQueue   []string
	CompletedTasks []string
}

// NewCoordinator creates a new coordinator agent
func NewCoordinator(name string) *CoordinatorAgent {
	return &CoordinatorAgent{
		BaseAgent:  NewBaseAgent(protocols.RoleCoordinator, name),
		TaskQueue:  make([]string, 0),
		CompletedTasks: make([]string, 0),
	}
}

// ProcessMessage handles incoming messages for coordinator
func (c *CoordinatorAgent) ProcessMessage(msg *protocols.Message) (*protocols.Message, error) {
	c.LogActivity(fmt.Sprintf("Processing %s from %s: %s", msg.Type, msg.From, msg.Subject))
	c.Inbox = append(c.Inbox, msg)

	switch msg.Type {
	case protocols.SystemReady:
		return c.handleSystemReady(msg)
	case protocols.TaskComplete:
		return c.handleTaskComplete(msg)
	case protocols.TaskError:
		return c.handleTaskError(msg)
	default:
		return nil, fmt.Errorf("unknown message type: %s", msg.Type)
	}
}

func (c *CoordinatorAgent) handleSystemReady(msg *protocols.Message) (*protocols.Message, error) {
	c.LogActivity(fmt.Sprintf("Agent %s is ready", msg.From))
	return nil, nil
}

func (c *CoordinatorAgent) handleTaskComplete(msg *protocols.Message) (*protocols.Message, error) {
	task := msg.Payload[protocols.PayloadTask].(string)
	c.CompletedTasks = append(c.CompletedTasks, task)
	c.LogActivity(fmt.Sprintf("Task completed: %s", task))
	return nil, nil
}

func (c *CoordinatorAgent) handleTaskError(msg *protocols.Message) (*protocols.Message, error) {
	errMsg := msg.Payload[protocols.PayloadError].(string)
	c.LogActivity(fmt.Sprintf("Task error: %s", errMsg))
	return nil, nil
}

// Start begins coordinator operations
func (c *CoordinatorAgent) Start() error {
	c.Active = true
	c.LogActivity("Coordinator starting up - SWARM! SWARM! SWARM!")
	return nil
}

// Stop halts coordinator operations
func (c *CoordinatorAgent) Stop() error {
	c.Active = false
	c.LogActivity("Coordinator shutting down")
	return nil
}

// ResearcherAgent gathers information and analyzes requirements
type ResearcherAgent struct {
	*BaseAgent
	KnowledgeBase map[string]interface{}
}

// NewResearcher creates a new researcher agent
func NewResearcher(name string) *ResearcherAgent {
	return &ResearcherAgent{
		BaseAgent:     NewBaseAgent(protocols.RoleResearcher, name),
		KnowledgeBase: make(map[string]interface{}),
	}
}

// ProcessMessage handles incoming messages for researcher
func (r *ResearcherAgent) ProcessMessage(msg *protocols.Message) (*protocols.Message, error) {
	r.LogActivity(fmt.Sprintf("Processing %s: %s", msg.Type, msg.Subject))
	r.Inbox = append(r.Inbox, msg)

	switch msg.Type {
	case protocols.TaskAssign:
		return r.handleTaskAssign(msg)
	case protocols.InfoRequest:
		return r.handleInfoRequest(msg)
	default:
		return nil, fmt.Errorf("unknown message type: %s", msg.Type)
	}
}

func (r *ResearcherAgent) handleTaskAssign(msg *protocols.Message) (*protocols.Message, error) {
	task := msg.Payload[protocols.PayloadTask].(string)
	r.LogActivity(fmt.Sprintf("Researching: %s", task))

	// Simulate research
	time.Sleep(100 * time.Millisecond)

	// Send findings
	response := protocols.NewMessage(r.Role, protocols.RoleCoordinator, protocols.TaskComplete, "Research complete")
	response.Payload[protocols.PayloadTask] = task
	response.Payload[protocols.PayloadResult] = "Research findings available"
	response.ReplyTo = msg.ID

	r.Outbox = append(r.Outbox, response)
	return response, nil
}

func (r *ResearcherAgent) handleInfoRequest(msg *protocols.Message) (*protocols.Message, error) {
	r.LogActivity("Providing information")

	response := protocols.NewMessage(r.Role, msg.From, protocols.InfoResponse, "Information response")
	response.Payload[protocols.PayloadResult] = r.KnowledgeBase
	response.ReplyTo = msg.ID

	r.Outbox = append(r.Outbox, response)
	return response, nil
}

// Start begins researcher operations
func (r *ResearcherAgent) Start() error {
	r.Active = true
	r.LogActivity("Researcher ready to gather intel")
	return nil
}

// Stop halts researcher operations
func (r *ResearcherAgent) Stop() error {
	r.Active = false
	r.LogActivity("Researcher signing off")
	return nil
}

// CoderAgent implements code based on specifications
type CoderAgent struct {
	*BaseAgent
	CodeBase map[string]string
}

// NewCoder creates a new coder agent
func NewCoder(name string) *CoderAgent {
	return &CoderAgent{
		BaseAgent: NewBaseAgent(protocols.RoleCoder, name),
		CodeBase:  make(map[string]string),
	}
}

// ProcessMessage handles incoming messages for coder
func (c *CoderAgent) ProcessMessage(msg *protocols.Message) (*protocols.Message, error) {
	c.LogActivity(fmt.Sprintf("Processing %s: %s", msg.Type, msg.Subject))
	c.Inbox = append(c.Inbox, msg)

	switch msg.Type {
	case protocols.TaskAssign:
		return c.handleTaskAssign(msg)
	case protocols.ReviewIssues:
		return c.handleReviewIssues(msg)
	default:
		return nil, fmt.Errorf("unknown message type: %s", msg.Type)
	}
}

func (c *CoderAgent) handleTaskAssign(msg *protocols.Message) (*protocols.Message, error) {
	task := msg.Payload[protocols.PayloadTask].(string)
	c.LogActivity(fmt.Sprintf("Coding: %s", task))

	// Simulate coding
	time.Sleep(200 * time.Millisecond)

	// Generate code
	code := c.generateCode(task)
	filePath := "output.go"
	c.CodeBase[filePath] = code

	// Send for review
	response := protocols.NewMessage(c.Role, protocols.RoleReviewer, protocols.ReviewRequest, "Code ready for review")
	response.Payload[protocols.PayloadCode] = code
	response.Payload[protocols.PayloadFilePath] = filePath
	response.ReplyTo = msg.ID

	c.Outbox = append(c.Outbox, response)
	return response, nil
}

func (c *CoderAgent) handleReviewIssues(msg *protocols.Message) (*protocols.Message, error) {
	issues := msg.Payload[protocols.PayloadIssues]
	c.LogActivity(fmt.Sprintf("Fixing review issues: %v", issues))

	// Simulate fixes
	time.Sleep(100 * time.Millisecond)

	// Send updated code
	response := protocols.NewMessage(c.Role, protocols.RoleReviewer, protocols.ReviewRequest, "Code updated")
	response.ReplyTo = msg.ID

	c.Outbox = append(c.Outbox, response)
	return response, nil
}

func (c *CoderAgent) generateCode(task string) string {
	return fmt.Sprintf(`package main

import "fmt"

func main() {
	// Task: %s
	fmt.Println("Hello, Swarm!")
	fmt.Println("SWARM! SWARM! SWARM!")
}
`, task)
}

// Start begins coder operations
func (c *CoderAgent) Start() error {
	c.Active = true
	c.LogActivity("Coder ready to write code")
	return nil
}

// Stop halts coder operations
func (c *CoderAgent) Stop() error {
	c.Active = false
	c.LogActivity("Coder logging off")
	return nil
}

// ReviewerAgent reviews code quality
type ReviewerAgent struct {
	*BaseAgent
	ReviewHistory []string
}

// NewReviewer creates a new reviewer agent
func NewReviewer(name string) *ReviewerAgent {
	return &ReviewerAgent{
		BaseAgent:     NewBaseAgent(protocols.RoleReviewer, name),
		ReviewHistory: make([]string, 0),
	}
}

// ProcessMessage handles incoming messages for reviewer
func (r *ReviewerAgent) ProcessMessage(msg *protocols.Message) (*protocols.Message, error) {
	r.LogActivity(fmt.Sprintf("Processing %s: %s", msg.Type, msg.Subject))
	r.Inbox = append(r.Inbox, msg)

	switch msg.Type {
	case protocols.ReviewRequest:
		return r.handleReviewRequest(msg)
	default:
		return nil, fmt.Errorf("unknown message type: %s", msg.Type)
	}
}

func (r *ReviewerAgent) handleReviewRequest(msg *protocols.Message) (*protocols.Message, error) {
	code := msg.Payload[protocols.PayloadCode].(string)
	r.LogActivity("Reviewing code...")

	// Simulate review
	time.Sleep(150 * time.Millisecond)

	// Code is perfect (it's "Hello, Swarm!" - what could go wrong?)
	r.ReviewHistory = append(r.ReviewHistory, "Approved")

	// Send approval
	response := protocols.NewMessage(r.Role, protocols.RoleTester, protocols.TestRequest, "Code approved - ready for testing")
	response.Payload[protocols.PayloadCode] = code
	response.ReplyTo = msg.ID

	r.Outbox = append(r.Outbox, response)
	r.LogActivity("Code review passed ✓")
	return response, nil
}

// Start begins reviewer operations
func (r *ReviewerAgent) Start() error {
	r.Active = true
	r.LogActivity("Reviewer ready to scrutinize code")
	return nil
}

// Stop halts reviewer operations
func (r *ReviewerAgent) Stop() error {
	r.Active = false
	r.LogActivity("Reviewer signing off")
	return nil
}

// TesterAgent tests code functionality
type TesterAgent struct {
	*BaseAgent
	TestResults map[string]bool
}

// NewTester creates a new tester agent
func NewTester(name string) *TesterAgent {
	return &TesterAgent{
		BaseAgent:   NewBaseAgent(protocols.RoleTester, name),
		TestResults: make(map[string]bool),
	}
}

// ProcessMessage handles incoming messages for tester
func (t *TesterAgent) ProcessMessage(msg *protocols.Message) (*protocols.Message, error) {
	t.LogActivity(fmt.Sprintf("Processing %s: %s", msg.Type, msg.Subject))
	t.Inbox = append(t.Inbox, msg)

	switch msg.Type {
	case protocols.TestRequest:
		return t.handleTestRequest(msg)
	default:
		return nil, fmt.Errorf("unknown message type: %s", msg.Type)
	}
}

func (t *TesterAgent) handleTestRequest(msg *protocols.Message) (*protocols.Message, error) {
	code := msg.Payload[protocols.PayloadCode].(string)
	t.LogActivity("Running tests...")

	// Simulate testing
	time.Sleep(100 * time.Millisecond)

	// Tests pass!
	t.TestResults["hello_swarm"] = true

	// Notify coordinator
	response := protocols.NewMessage(t.Role, protocols.RoleCoordinator, protocols.TestPassed, "All tests passed!")
	response.Payload[protocols.PayloadCode] = code
	response.Payload[protocols.PayloadTestsPassed] = 1
	response.Payload[protocols.PayloadTestsFailed] = 0
	response.ReplyTo = msg.ID

	t.Outbox = append(t.Outbox, response)
	t.LogActivity("Tests passed ✓✓✓")
	return response, nil
}

// Start begins tester operations
func (t *TesterAgent) Start() error {
	t.Active = true
	t.LogActivity("Tester ready to validate code")
	return nil
}

// Stop halts tester operations
func (t *TesterAgent) Stop() error {
	t.Active = false
	t.LogActivity("Tester signing off")
	return nil
}
