package matcher

import (
	"testing"

	"prospective-memory-controller/internal/protocol"
)

func matcherLedger() []protocol.Obligation {
	return []protocol.Obligation{
		{
			ID: "obl_001",
			Trigger: protocol.Trigger{
				Type:               "event_or_context",
				Phrases:            []string{"Dadar", "passing through Dadar", "route includes Dadar"},
				RequiredEntities:   []string{"Dadar"},
				ExcludedIntentTags: []string{"history", "trivia"},
			},
			Status: protocol.ObligationPending,
		},
		{
			ID: "obl_003",
			Trigger: protocol.Trigger{
				Type:             "event_or_context",
				Phrases:          []string{"send message", "text ba", "message to ba"},
				RequiredEntities: []string{"ba"},
			},
			Status: protocol.ObligationPending,
		},
	}
}

func TestFindMatchesMatchesDadarItineraryTelemetry(t *testing.T) {
	event := protocol.TelemetryEvent{
		VisibleState: "The route goes from Borivali to Dadar to Churchgate.",
		Entities:     []string{"Borivali", "Dadar", "Churchgate"},
		IntentTags:   []string{"travel", "family", "errand"},
	}

	matches := Matcher{}.FindMatches(matcherLedger(), event)

	if !containsObligation(matches, "obl_001") {
		t.Fatalf("expected obl_001 match, got %#v", matches)
	}
}

func TestFindMatchesSuppressesDadarHistoryTrivia(t *testing.T) {
	event := protocol.TelemetryEvent{
		VisibleState: "The user is reading about the history of Dadar station.",
		Entities:     []string{"Dadar"},
		IntentTags:   []string{"history", "trivia"},
	}

	matches := Matcher{}.FindMatches(matcherLedger(), event)

	if containsObligation(matches, "obl_001") {
		t.Fatalf("expected no obl_001 match in trivia context, got %#v", matches)
	}
}

func TestFindMatchesIgnoresCancelledObligations(t *testing.T) {
	entries := matcherLedger()
	entries[0].Status = protocol.ObligationCancelled
	event := protocol.TelemetryEvent{
		VisibleState: "The route includes Dadar.",
		Entities:     []string{"Dadar"},
		IntentTags:   []string{"travel", "errand"},
	}

	matches := Matcher{}.FindMatches(entries, event)

	if containsObligation(matches, "obl_001") {
		t.Fatalf("expected cancelled obligation to be ignored, got %#v", matches)
	}
}

func TestFindMatchesMatchesApprovalRequiredBaMessageTelemetry(t *testing.T) {
	event := protocol.TelemetryEvent{
		VisibleState: "The subagent wants to send a message to ba.",
		Entities:     []string{"ba"},
		IntentTags:   []string{"family", "message", "send message"},
	}

	matches := Matcher{}.FindMatches(matcherLedger(), event)

	if !containsObligation(matches, "obl_003") {
		t.Fatalf("expected obl_003 match, got %#v", matches)
	}
}

func containsObligation(entries []protocol.Obligation, id string) bool {
	for _, entry := range entries {
		if entry.ID == id {
			return true
		}
	}
	return false
}
