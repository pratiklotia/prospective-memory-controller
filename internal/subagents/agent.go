package subagents

import (
	"context"

	"prospective-memory-controller/internal/protocol"
)

type Agent interface {
	ID() string
	Run(ctx context.Context, task protocol.Task) (protocol.AgentRun, error)
	ApplyInterrupt(ctx context.Context, run protocol.AgentRun, interrupt protocol.Interrupt) (protocol.AgentRun, error)
}
