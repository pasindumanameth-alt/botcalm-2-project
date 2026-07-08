package block

import (
	"strings"
	"testing"

	"toyblockchain/internal/tx"
)

func sampleTxs() []tx.Transaction {
	return []tx.Transaction{
		{Sender: "alice", Recipient: "bob", Amount: 10},
	}
}

func TestHashDeterministic(t *testing.T) {
	b := &Block{
		Height:       1,
		Timestamp:    1234567890,
		Transactions: sampleTxs(),
		PrevHash:     "abc123",
		Nonce:        42,
	}

	h1 := b.ComputeHash()
	h2 := b.ComputeHash()

	if h1 != h2 {
		t.Fatalf("expected identical hashes, got %s and %s", h1, h2)
	}
}

func TestHashChangesWithNonce(t *testing.T) {
	b := &Block{Height: 1, Timestamp: 1, PrevHash: "x", Nonce: 1}
	h1 := b.ComputeHash()
	b.Nonce = 2
	h2 := b.ComputeHash()

	if h1 == h2 {
		t.Fatalf("expected hash to change when nonce changes")
	}
}

func TestMineMeetsDifficulty(t *testing.T) {
	b := &Block{
		Height:       1,
		Timestamp:    1234567890,
		Transactions: sampleTxs(),
		PrevHash:     "abc123",
	}

	difficulty := 3
	_, _ = b.Mine(difficulty)

	target := strings.Repeat("0", difficulty)
	if !strings.HasPrefix(b.Hash, target) {
		t.Fatalf("expected hash to start with %q, got %s", target, b.Hash)
	}

	recomputed := b.ComputeHash()
	if recomputed != b.Hash {
		t.Fatalf("stored hash does not match recomputed hash for stored nonce")
	}
}
