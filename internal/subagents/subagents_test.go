package subagents

import (
	"context"
	"strings"
	"testing"

	"prospective-memory-controller/internal/protocol"
)

func TestItineraryAgentEmitsDadarTelemetry(t *testing.T) {
	run, err := ItineraryAgent{}.Run(context.Background(), protocol.Task{ID: "task_001"})
	if err != nil {
		t.Fatal(err)
	}

	if run.AgentID != "itinerary_agent" {
		t.Fatalf("AgentID = %q, want itinerary_agent", run.AgentID)
	}
	if len(run.Telemetry) != 1 {
		t.Fatalf("telemetry length = %d, want 1", len(run.Telemetry))
	}
	if !containsString(run.Telemetry[0].Entities, "Dadar") {
		t.Fatalf("telemetry entities = %#v, want Dadar", run.Telemetry[0].Entities)
	}
}

func TestItineraryAgentApplyInterruptInjectsFarsanReminder(t *testing.T) {
	agent := ItineraryAgent{}
	run, err := agent.Run(context.Background(), protocol.Task{ID: "task_001"})
	if err != nil {
		t.Fatal(err)
	}

	updated, err := agent.ApplyInterrupt(context.Background(), run, protocol.Interrupt{
		Type:           protocol.InterruptSoftReminder,
		RequiredAction: "Inject this reminder into the current task: buy farsan for mami.",
	})
	if err != nil {
		t.Fatal(err)
	}

	if !strings.Contains(updated.FinalOutput, "farsan") {
		t.Fatalf("FinalOutput = %q, want farsan reminder", updated.FinalOutput)
	}
}

func TestResearchAgentEmitsHistoryTriviaTags(t *testing.T) {
	run, err := ResearchAgent{}.Run(context.Background(), protocol.Task{ID: "task_002"})
	if err != nil {
		t.Fatal(err)
	}

	if !containsString(run.Telemetry[0].IntentTags, "history") || !containsString(run.Telemetry[0].IntentTags, "trivia") {
		t.Fatalf("intent tags = %#v, want history and trivia", run.Telemetry[0].IntentTags)
	}
}

func TestMessageAgentApplyInterruptWaitsForApproval(t *testing.T) {
	agent := MessageAgent{}
	run, err := agent.Run(context.Background(), protocol.Task{ID: "task_003"})
	if err != nil {
		t.Fatal(err)
	}

	updated, err := agent.ApplyInterrupt(context.Background(), run, protocol.Interrupt{Type: protocol.InterruptAskUser})
	if err != nil {
		t.Fatal(err)
	}

	if !strings.Contains(updated.FinalOutput, "Not sent") {
		t.Fatalf("FinalOutput = %q, want not sent approval note", updated.FinalOutput)
	}
}

func containsString(items []string, want string) bool {
	for _, item := range items {
		if item == want {
			return true
		}
	}
	return false
}
