package ledger

import (
	"testing"

	"toyblockchain/internal/tx"
)

func TestCoinbaseIncreasesBalance(t *testing.T) {
	l := New()
	l.Apply(tx.Transaction{Sender: tx.CoinbaseSender, Recipient: "alice", Amount: 100})

	if l.Balance("alice") != 100 {
		t.Fatalf("expected balance 100, got %v", l.Balance("alice"))
	}
}

func TestCanApplyRejectsOverspend(t *testing.T) {
	l := New()
	l.Apply(tx.Transaction{Sender: tx.CoinbaseSender, Recipient: "alice", Amount: 100})

	overspend := tx.Transaction{Sender: "alice", Recipient: "bob", Amount: 150}
	if l.CanApply(overspend) {
		t.Fatal("expected overspend to be rejected")
	}
}

func TestApplyTransfersBalance(t *testing.T) {
	l := New()
	l.Apply(tx.Transaction{Sender: tx.CoinbaseSender, Recipient: "alice", Amount: 100})
	l.Apply(tx.Transaction{Sender: "alice", Recipient: "bob", Amount: 40})

	if l.Balance("alice") != 60 {
		t.Fatalf("expected alice=60, got %v", l.Balance("alice"))
	}
	if l.Balance("bob") != 40 {
		t.Fatalf("expected bob=40, got %v", l.Balance("bob"))
	}
}

func TestCoinbaseCaseInsensitive(t *testing.T) {
	l := New()
	l.Apply(tx.Transaction{Sender: "coinbase", Recipient: "alice", Amount: 50})

	if l.Balance("alice") != 50 {
		t.Fatalf("expected lowercase 'coinbase' to mint funds, got balance %v", l.Balance("alice"))
	}
}
