package protocol

type ObligationStatus string

const (
	ObligationPending   ObligationStatus = "pending"
	ObligationCancelled ObligationStatus = "cancelled"
	ObligationResolved  ObligationStatus = "resolved"
)

type InterruptType string

const (
	InterruptNone             InterruptType = "no_interrupt"
	InterruptSoftReminder     InterruptType = "soft_reminder"
	InterruptBlocking         InterruptType = "blocking_interrupt"
	InterruptAskUser          InterruptType = "ask_user"
	InterruptCancelStale      InterruptType = "cancel_stale"
	InterruptUpdateObligation InterruptType = "update_obligation"
)

type Trigger struct {
	Type               string
	Phrases            []string
	RequiredEntities   []string
	ExcludedIntentTags []string
}

type Obligation struct {
	ID               string
	Source           string
	Text             string
	Trigger          Trigger
	Context          string
	Priority         string
	ApprovalRequired bool
	Status           ObligationStatus
	Expiry           string
	Evidence         []Evidence
	Resolution       string
}

type Evidence struct {
	AgentID      string
	TaskID       string
	VisibleState string
	Decision     string
}

type TelemetryEvent struct {
	EventType         string
	AgentID           string
	TaskID            string
	VisibleState      string
	Entities          []string
	IntentTags        []string
	RiskTags          []string
	Confidence        float64
	NeedsParentReview bool
}

type Interrupt struct {
	Type            InterruptType
	ObligationID    string
	TargetAgentID   string
	Reason          string
	ContextToInject string
	RequiredAction  string
	Severity        string
}

type Task struct {
	ID          string
	Kind        string
	Instruction string
}

type AgentRun struct {
	AgentID     string
	TaskID      string
	Telemetry   []TelemetryEvent
	FinalOutput string
}

type ScenarioResult struct {
	Title       string
	Ledger      []Obligation
	Telemetry   []TelemetryEvent
	Interrupts  []Interrupt
	FinalOutput string
}
