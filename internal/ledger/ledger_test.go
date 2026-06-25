package ledger

import (
	"testing"

	"prospective-memory-controller/internal/protocol"
)

func testLedger() []protocol.Obligation {
	return []protocol.Obligation{
		{
			ID:     "obl_001",
			Status: protocol.ObligationPending,
			Evidence: []protocol.Evidence{
				{AgentID: "seed"},
			},
		},
		{
			ID:     "obl_002",
			Status: protocol.ObligationPending,
		},
	}
}

func TestCancelMarksOnlySelectedObligationsCancelled(t *testing.T) {
	updated := Cancel(testLedger(), "obl_001")

	if got := updated[0].Status; got != protocol.ObligationCancelled {
		t.Fatalf("updated[0].Status = %q, want %q", got, protocol.ObligationCancelled)
	}
	if got := updated[1].Status; got != protocol.ObligationPending {
		t.Fatalf("updated[1].Status = %q, want %q", got, protocol.ObligationPending)
	}
}

func TestRecordEvidenceAppendsWithoutChangingUnrelatedObligations(t *testing.T) {
	entries := testLedger()
	updated := RecordEvidence(entries, "obl_001", protocol.Evidence{
		AgentID:      "itinerary_agent",
		TaskID:       "task_001",
		VisibleState: "route includes Dadar",
		Decision:     "soft_reminder",
	})

	if got := len(entries[0].Evidence); got != 1 {
		t.Fatalf("original evidence length = %d, want 1", got)
	}
	if got := len(updated[0].Evidence); got != 2 {
		t.Fatalf("updated evidence length = %d, want 2", got)
	}
	if got := len(updated[1].Evidence); got != 0 {
		t.Fatalf("unrelated evidence length = %d, want 0", got)
	}
}

func TestResolveMarksObligationResolvedWithResolution(t *testing.T) {
	updated := Resolve(testLedger(), "obl_001", "Reminder injected into itinerary.")

	if got := updated[0].Status; got != protocol.ObligationResolved {
		t.Fatalf("status = %q, want %q", got, protocol.ObligationResolved)
	}
	if got := updated[0].Resolution; got != "Reminder injected into itinerary." {
		t.Fatalf("resolution = %q", got)
	}
}
