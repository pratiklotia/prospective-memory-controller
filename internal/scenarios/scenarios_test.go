package scenarios

import (
	"context"
	"strings"
	"testing"

	"prospective-memory-controller/internal/protocol"
)

func TestRunCorrectReturnsSoftReminderAndFarsanOutput(t *testing.T) {
	result, err := Run(context.Background(), "correct")
	if err != nil {
		t.Fatal(err)
	}

	if !containsInterrupt(result.Interrupts, protocol.InterruptSoftReminder) {
		t.Fatalf("interrupts = %#v, want soft_reminder", result.Interrupts)
	}
	if !strings.Contains(result.FinalOutput, "farsan") {
		t.Fatalf("FinalOutput = %q, want farsan", result.FinalOutput)
	}
}

func TestRunFalsePositiveReturnsNoInterrupt(t *testing.T) {
	result, err := Run(context.Background(), "false-positive")
	if err != nil {
		t.Fatal(err)
	}

	if len(result.Interrupts) != 1 || result.Interrupts[0].Type != protocol.InterruptNone {
		t.Fatalf("interrupts = %#v, want one no_interrupt", result.Interrupts)
	}
	if strings.Contains(result.FinalOutput, "farsan") {
		t.Fatalf("FinalOutput = %q, did not expect farsan", result.FinalOutput)
	}
}

func TestRunInvalidationKeepsDadarObligationCancelled(t *testing.T) {
	result, err := Run(context.Background(), "invalidation")
	if err != nil {
		t.Fatal(err)
	}

	entry := findObligation(result.Ledger, "obl_001")
	if entry == nil {
		t.Fatal("obl_001 missing")
	}
	if entry.Status != protocol.ObligationCancelled {
		t.Fatalf("obl_001 status = %q, want cancelled", entry.Status)
	}
	if strings.Contains(result.FinalOutput, "farsan") {
		t.Fatalf("FinalOutput = %q, did not expect farsan", result.FinalOutput)
	}
}

func TestRunApprovalReturnsAskUser(t *testing.T) {
	result, err := Run(context.Background(), "approval")
	if err != nil {
		t.Fatal(err)
	}

	if !containsInterrupt(result.Interrupts, protocol.InterruptAskUser) {
		t.Fatalf("interrupts = %#v, want ask_user", result.Interrupts)
	}
	if !strings.Contains(result.FinalOutput, "Not sent") {
		t.Fatalf("FinalOutput = %q, want not sent approval note", result.FinalOutput)
	}
}

func containsInterrupt(interrupts []protocol.Interrupt, want protocol.InterruptType) bool {
	for _, interrupt := range interrupts {
		if interrupt.Type == want {
			return true
		}
	}
	return false
}

func findObligation(entries []protocol.Obligation, id string) *protocol.Obligation {
	for i := range entries {
		if entries[i].ID == id {
			return &entries[i]
		}
	}
	return nil
}
