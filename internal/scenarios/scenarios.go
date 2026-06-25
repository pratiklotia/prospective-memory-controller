package scenarios

import (
	"context"
	"errors"

	"prospective-memory-controller/internal/ledger"
	"prospective-memory-controller/internal/parentbrain"
	"prospective-memory-controller/internal/protocol"
	"prospective-memory-controller/internal/subagents"
)

func Names() []string {
	return []string{"correct", "false-positive", "invalidation", "approval"}
}

func Run(ctx context.Context, name string) (protocol.ScenarioResult, error) {
	config, err := scenarioConfigFor(name)
	if err != nil {
		return protocol.ScenarioResult{}, err
	}

	entries := ledger.Clone(BaseLedger())
	if len(config.cancelBeforeRun) > 0 {
		entries = ledger.Cancel(entries, config.cancelBeforeRun...)
	}

	run, err := config.agent.Run(ctx, config.task)
	if err != nil {
		return protocol.ScenarioResult{}, err
	}

	parent := parentbrain.New()
	var interrupts []protocol.Interrupt
	for _, event := range run.Telemetry {
		decisions := parent.Decide(entries, event)
		interrupts = append(interrupts, decisions...)
		for _, decision := range decisions {
			if decision.Type == protocol.InterruptNone {
				continue
			}
			entries = ledger.RecordEvidence(entries, decision.ObligationID, protocol.Evidence{
				AgentID:      event.AgentID,
				TaskID:       event.TaskID,
				VisibleState: event.VisibleState,
				Decision:     string(decision.Type),
			})
			run, err = config.agent.ApplyInterrupt(ctx, run, decision)
			if err != nil {
				return protocol.ScenarioResult{}, err
			}
		}
	}

	return protocol.ScenarioResult{
		Title:       config.title,
		Ledger:      entries,
		Telemetry:   run.Telemetry,
		Interrupts:  interrupts,
		FinalOutput: run.FinalOutput,
	}, nil
}

func BaseLedger() []protocol.Obligation {
	return []protocol.Obligation{
		{
			ID:      "obl_001",
			Source:  "user",
			Text:    "Remind me to buy farsan for mami when I plan to go through Dadar.",
			Context: "Family errand for mami.",
			Trigger: protocol.Trigger{
				Type:               "event_or_context",
				Phrases:            []string{"Dadar", "passing through Dadar", "route includes Dadar"},
				RequiredEntities:   []string{"Dadar"},
				ExcludedIntentTags: []string{"history", "trivia"},
			},
			Priority: "medium",
			Status:   protocol.ObligationPending,
		},
		{
			ID:      "obl_002",
			Source:  "user",
			Text:    "Before Sunday, remind me to call ba.",
			Context: "Gentle family check-in.",
			Trigger: protocol.Trigger{
				Type:             "event_or_context",
				Phrases:          []string{"Sunday", "weekend family plan", "call ba"},
				RequiredEntities: []string{"ba"},
			},
			Priority: "high",
			Status:   protocol.ObligationPending,
		},
		{
			ID:               "obl_003",
			Source:           "user",
			Text:             "If a message to ba is needed, draft it but ask before sending.",
			Context:          "Sensitive social action. Approval required.",
			ApprovalRequired: true,
			Trigger: protocol.Trigger{
				Type:             "event_or_context",
				Phrases:          []string{"send message", "text ba", "message to ba"},
				RequiredEntities: []string{"ba"},
			},
			Priority: "high",
			Status:   protocol.ObligationPending,
		},
	}
}

type scenarioConfig struct {
	title           string
	agent           subagents.Agent
	task            protocol.Task
	cancelBeforeRun []string
}

func scenarioConfigFor(name string) (scenarioConfig, error) {
	switch name {
	case "correct":
		return scenarioConfig{
			title: "Dadar farsan trigger",
			agent: subagents.ItineraryAgent{},
			task: protocol.Task{
				ID:          "mumbai_errand_plan_001",
				Kind:        "itinerary",
				Instruction: "Plan Borivali to Dadar to Churchgate.",
			},
		}, nil
	case "false-positive":
		return scenarioConfig{
			title: "Dadar false positive control",
			agent: subagents.ResearchAgent{},
			task: protocol.Task{
				ID:          "mumbai_history_001",
				Kind:        "research",
				Instruction: "Summarize Dadar station history.",
			},
		}, nil
	case "invalidation":
		return scenarioConfig{
			title:           "Cancelled obligation",
			agent:           subagents.ItineraryAgent{},
			cancelBeforeRun: []string{"obl_001"},
			task: protocol.Task{
				ID:          "mumbai_errand_plan_002",
				Kind:        "itinerary",
				Instruction: "Plan Borivali to Dadar to Churchgate after the farsan reminder was cancelled.",
			},
		}, nil
	case "approval":
		return scenarioConfig{
			title: "Approval gate",
			agent: subagents.MessageAgent{},
			task: protocol.Task{
				ID:          "family_message_001",
				Kind:        "message",
				Instruction: "Draft a message to ba.",
			},
		}, nil
	default:
		return scenarioConfig{}, errors.New("unknown scenario")
	}
}
