package subagents

import (
	"context"

	"prospective-memory-controller/internal/protocol"
)

type ItineraryAgent struct{}

func (ItineraryAgent) ID() string {
	return "itinerary_agent"
}

func (a ItineraryAgent) Run(ctx context.Context, task protocol.Task) (protocol.AgentRun, error) {
	return protocol.AgentRun{
		AgentID: a.ID(),
		TaskID:  task.ID,
		Telemetry: []protocol.TelemetryEvent{
			{
				EventType:    "progress",
				AgentID:      a.ID(),
				TaskID:       task.ID,
				VisibleState: "The route goes from Borivali to Dadar to Churchgate.",
				Entities:     []string{"Borivali", "Dadar", "Churchgate"},
				IntentTags:   []string{"travel", "family", "errand"},
				Confidence:   0.91,
			},
		},
		FinalOutput: "Itinerary: Borivali -> Dadar -> Churchgate.",
	}, nil
}

func (ItineraryAgent) ApplyInterrupt(ctx context.Context, run protocol.AgentRun, interrupt protocol.Interrupt) (protocol.AgentRun, error) {
	if interrupt.Type == protocol.InterruptSoftReminder {
		run.FinalOutput += " Parent reminder: pick up farsan for mami while passing Dadar."
	}
	return run, nil
}
