package tx

import "testing"

func TestValidateRejectsNonPositiveAmount(t *testing.T) {
	tr := Transaction{Sender: "alice", Recipient: "bob", Amount: 0}
	if err := tr.Validate(); err == nil {
		t.Fatal("expected error for zero amount, got nil")
	}

	tr2 := Transaction{Sender: "alice", Recipient: "bob", Amount: -5}
	if err := tr2.Validate(); err == nil {
		t.Fatal("expected error for negative amount, got nil")
	}
}

func TestValidateAcceptsPositiveAmount(t *testing.T) {
	tr := Transaction{Sender: "alice", Recipient: "bob", Amount: 10}
	if err := tr.Validate(); err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
}
