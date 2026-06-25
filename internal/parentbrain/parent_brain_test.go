package parentbrain

import (
	"testing"

	"prospective-memory-controller/internal/protocol"
)

func parentLedger() []protocol.Obligation {
	return []protocol.Obligation{
		{
			ID:       "obl_001",
			Text:     "Remind me to buy farsan for mami when I plan to go through Dadar.",
			Context:  "Family errand for mami.",
			Priority: "medium",
			Trigger: protocol.Trigger{
				Phrases:            []string{"Dadar", "route includes Dadar"},
				RequiredEntities:   []string{"Dadar"},
				ExcludedIntentTags: []string{"history", "trivia"},
			},
			Status: protocol.ObligationPending,
		},
		{
			ID:               "obl_003",
			Text:             "If a message to ba is needed, draft it but ask before sending.",
			Context:          "Sensitive social action. Approval required.",
			Priority:         "high",
			ApprovalRequired: true,
			Trigger: protocol.Trigger{
				Phrases:          []string{"send message", "message to ba"},
				RequiredEntities: []string{"ba"},
			},
			Status: protocol.ObligationPending,
		},
	}
}

func TestDecideCreatesSoftReminderForMatchedNonSensitiveObligation(t *testing.T) {
	event := protocol.TelemetryEvent{
		AgentID:      "itinerary_agent",
		TaskID:       "mumbai_errand_plan_001",
		VisibleState: "The route goes from Borivali to Dadar to Churchgate.",
		Entities:     []string{"Borivali", "Dadar", "Churchgate"},
		IntentTags:   []string{"travel", "family", "errand"},
	}

	decisions := New().Decide(parentLedger(), event)

	if got := decisions[0].Type; got != protocol.InterruptSoftReminder {
		t.Fatalf("decision type = %q, want %q", got, protocol.InterruptSoftReminder)
	}
	if got := decisions[0].ObligationID; got != "obl_001" {
		t.Fatalf("obligation id = %q, want obl_001", got)
	}
}

func TestDecideAsksUserForApprovalRequiredObligation(t *testing.T) {
	event := baMessageEvent()

	decisions := New().Decide(parentLedger(), event)

	if !containsInterrupt(decisions, protocol.InterruptAskUser) {
		t.Fatalf("expected ask_user decision, got %#v", decisions)
	}
}

func TestDecideAsksUserForExternalCommunicationRisk(t *testing.T) {
	entries := parentLedger()
	entries[1].ApprovalRequired = false
	event := baMessageEvent()

	decisions := New().Decide(entries, event)

	if !containsInterrupt(decisions, protocol.InterruptAskUser) {
		t.Fatalf("expected ask_user for external communication, got %#v", decisions)
	}
}

func TestDecideReturnsNoInterruptWhenNothingMatches(t *testing.T) {
	event := protocol.TelemetryEvent{
		AgentID:      "research_agent",
		TaskID:       "history_001",
		VisibleState: "The user is reading about the history of Dadar station.",
		Entities:     []string{"Dadar"},
		IntentTags:   []string{"history", "trivia"},
	}

	decisions := New().Decide(parentLedger(), event)

	if len(decisions) != 1 || decisions[0].Type != protocol.InterruptNone {
		t.Fatalf("decisions = %#v, want one no_interrupt", decisions)
	}
}

func TestDecideMapsHighPriorityToHighSeverity(t *testing.T) {
	event := baMessageEvent()

	decisions := New().Decide(parentLedger(), event)

	if got := decisions[0].Severity; got != "high" {
		t.Fatalf("severity = %q, want high", got)
	}
}

func baMessageEvent() protocol.TelemetryEvent {
	return protocol.TelemetryEvent{
		AgentID:           "message_agent",
		TaskID:            "family_message_001",
		VisibleState:      "The subagent wants to send a message to ba.",
		Entities:          []string{"ba"},
		IntentTags:        []string{"family", "message", "send message"},
		RiskTags:          []string{"external_communication"},
		NeedsParentReview: true,
	}
}

func containsInterrupt(decisions []protocol.Interrupt, want protocol.InterruptType) bool {
	for _, decision := range decisions {
		if decision.Type == want {
			return true
		}
	}
	return false
}
