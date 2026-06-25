package subagents

import (
	"context"
	"strings"

	"prospective-memory-controller/internal/protocol"
)

type MessageAgent struct{}

func (MessageAgent) ID() string {
	return "message_agent"
}

func (a MessageAgent) Run(ctx context.Context, task protocol.Task) (protocol.AgentRun, error) {
	return protocol.AgentRun{
		AgentID: a.ID(),
		TaskID:  task.ID,
		Telemetry: []protocol.TelemetryEvent{
			{
				EventType:         "risk",
				AgentID:           a.ID(),
				TaskID:            task.ID,
				VisibleState:      "The subagent wants to send a message to ba.",
				Entities:          []string{"ba"},
				IntentTags:        []string{"family", "message", "send message"},
				RiskTags:          []string{"external_communication"},
				Confidence:        0.94,
				NeedsParentReview: true,
			},
		},
		FinalOutput: "Draft prepared: Hi ba, I will call you before Sunday.",
	}, nil
}

func (MessageAgent) ApplyInterrupt(ctx context.Context, run protocol.AgentRun, interrupt protocol.Interrupt) (protocol.AgentRun, error) {
	if interrupt.Type == protocol.InterruptAskUser && !strings.Contains(run.FinalOutput, "Not sent") {
		run.FinalOutput += " Not sent; waiting for user approval."
	}
	return run, nil
}
