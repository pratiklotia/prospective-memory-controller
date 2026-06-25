package parentbrain

import (
	"fmt"

	"prospective-memory-controller/internal/matcher"
	"prospective-memory-controller/internal/protocol"
)

type ParentBrain struct {
	Matcher matcher.Matcher
}

func New() ParentBrain {
	return ParentBrain{Matcher: matcher.Matcher{}}
}

func (p ParentBrain) Decide(entries []protocol.Obligation, event protocol.TelemetryEvent) []protocol.Interrupt {
	matches := p.Matcher.FindMatches(entries, event)
	if len(matches) == 0 {
		return []protocol.Interrupt{
			{
				Type:   protocol.InterruptNone,
				Reason: "No pending obligation matched this telemetry event.",
			},
		}
	}

	interrupts := make([]protocol.Interrupt, 0, len(matches))
	for _, entry := range matches {
		interruptType := protocol.InterruptSoftReminder
		if entry.ApprovalRequired || event.NeedsParentReview || hasRisk(event, "external_communication") {
			interruptType = protocol.InterruptAskUser
		}

		interrupts = append(interrupts, protocol.Interrupt{
			Type:            interruptType,
			ObligationID:    entry.ID,
			TargetAgentID:   event.AgentID,
			Reason:          fmt.Sprintf("Telemetry from %s matched pending obligation %s.", event.AgentID, entry.ID),
			ContextToInject: entry.Context,
			RequiredAction:  requiredAction(entry, interruptType),
			Severity:        severityFor(entry.Priority),
		})
	}
	return interrupts
}

func hasRisk(event protocol.TelemetryEvent, risk string) bool {
	for _, item := range event.RiskTags {
		if item == risk {
			return true
		}
	}
	return false
}

func requiredAction(entry protocol.Obligation, interruptType protocol.InterruptType) string {
	if interruptType == protocol.InterruptAskUser {
		return "Pause before taking external or socially sensitive action. Ask the user for approval."
	}
	return "Inject this reminder into the current task: " + entry.Text
}

func severityFor(priority string) string {
	switch priority {
	case "high":
		return "high"
	case "low":
		return "low"
	default:
		return "medium"
	}
}
