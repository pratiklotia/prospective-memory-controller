package matcher

import (
	"strings"

	"prospective-memory-controller/internal/protocol"
)

type Matcher struct{}

func (Matcher) FindMatches(entries []protocol.Obligation, event protocol.TelemetryEvent) []protocol.Obligation {
	var matches []protocol.Obligation
	for _, entry := range entries {
		if entry.Status != protocol.ObligationPending {
			continue
		}
		if hasExcludedTag(entry, event) {
			continue
		}
		if !hasRequiredEntities(entry, event) {
			continue
		}
		if !hasPhraseMatch(entry, event) {
			continue
		}
		matches = append(matches, entry)
	}
	return matches
}

func hasExcludedTag(entry protocol.Obligation, event protocol.TelemetryEvent) bool {
	tags := make(map[string]struct{}, len(event.IntentTags))
	for _, tag := range event.IntentTags {
		tags[normalize(tag)] = struct{}{}
	}
	for _, excluded := range entry.Trigger.ExcludedIntentTags {
		if _, ok := tags[normalize(excluded)]; ok {
			return true
		}
	}
	return false
}

func hasRequiredEntities(entry protocol.Obligation, event protocol.TelemetryEvent) bool {
	entities := make(map[string]struct{}, len(event.Entities))
	for _, entity := range event.Entities {
		entities[normalize(entity)] = struct{}{}
	}
	for _, required := range entry.Trigger.RequiredEntities {
		if _, ok := entities[normalize(required)]; !ok {
			return false
		}
	}
	return true
}

func hasPhraseMatch(entry protocol.Obligation, event protocol.TelemetryEvent) bool {
	text := normalize(event.VisibleState + " " + strings.Join(event.IntentTags, " "))
	for _, phrase := range entry.Trigger.Phrases {
		if strings.Contains(text, normalize(phrase)) {
			return true
		}
	}
	return false
}

func normalize(value string) string {
	return strings.ToLower(strings.TrimSpace(value))
}
