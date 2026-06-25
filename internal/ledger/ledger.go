package ledger

import "prospective-memory-controller/internal/protocol"

func Clone(entries []protocol.Obligation) []protocol.Obligation {
	cloned := make([]protocol.Obligation, len(entries))
	for i, entry := range entries {
		cloned[i] = cloneEntry(entry)
	}
	return cloned
}

func Cancel(entries []protocol.Obligation, ids ...string) []protocol.Obligation {
	cancelled := make(map[string]struct{}, len(ids))
	for _, id := range ids {
		cancelled[id] = struct{}{}
	}

	updated := Clone(entries)
	for i := range updated {
		if _, ok := cancelled[updated[i].ID]; ok {
			updated[i].Status = protocol.ObligationCancelled
			updated[i].Resolution = "Cancelled before trigger."
		}
	}
	return updated
}

func RecordEvidence(entries []protocol.Obligation, obligationID string, evidence protocol.Evidence) []protocol.Obligation {
	updated := Clone(entries)
	for i := range updated {
		if updated[i].ID == obligationID {
			updated[i].Evidence = append(updated[i].Evidence, evidence)
		}
	}
	return updated
}

func Resolve(entries []protocol.Obligation, obligationID string, resolution string) []protocol.Obligation {
	updated := Clone(entries)
	for i := range updated {
		if updated[i].ID == obligationID {
			updated[i].Status = protocol.ObligationResolved
			updated[i].Resolution = resolution
		}
	}
	return updated
}

func cloneEntry(entry protocol.Obligation) protocol.Obligation {
	entry.Trigger.Phrases = append([]string(nil), entry.Trigger.Phrases...)
	entry.Trigger.RequiredEntities = append([]string(nil), entry.Trigger.RequiredEntities...)
	entry.Trigger.ExcludedIntentTags = append([]string(nil), entry.Trigger.ExcludedIntentTags...)
	entry.Evidence = append([]protocol.Evidence(nil), entry.Evidence...)
	return entry
}
