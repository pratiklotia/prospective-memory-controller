package subagents

import (
	"context"

	"prospective-memory-controller/internal/protocol"
)

type ResearchAgent struct{}

func (ResearchAgent) ID() string {
	return "research_agent"
}

func (a ResearchAgent) Run(ctx context.Context, task protocol.Task) (protocol.AgentRun, error) {
	return protocol.AgentRun{
		AgentID: a.ID(),
		TaskID:  task.ID,
		Telemetry: []protocol.TelemetryEvent{
			{
				EventType:    "observation",
				AgentID:      a.ID(),
				TaskID:       task.ID,
				VisibleState: "The user is reading about the history of Dadar station.",
				Entities:     []string{"Dadar"},
				IntentTags:   []string{"history", "trivia"},
				Confidence:   0.88,
			},
		},
		FinalOutput: "Research note: Dadar station has historical importance in Mumbai.",
	}, nil
}

func (ResearchAgent) ApplyInterrupt(ctx context.Context, run protocol.AgentRun, interrupt protocol.Interrupt) (protocol.AgentRun, error) {
	return run, nil
}
