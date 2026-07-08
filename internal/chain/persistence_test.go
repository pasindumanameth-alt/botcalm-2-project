package chain

import (
	"os"
	"path/filepath"
	"testing"

	"toyblockchain/internal/tx"
)

func TestSaveAndLoadRoundTrip(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "chain.json")

	c := NewChain(2)
	_ = c.AddTransaction(tx.Transaction{Sender: tx.CoinbaseSender, Recipient: "alice", Amount: 100})
	c.MineBlock()
	_ = c.AddTransaction(tx.Transaction{Sender: "alice", Recipient: "bob", Amount: 30})
	c.MineBlock()

	if err := c.SaveToFile(path); err != nil {
		t.Fatalf("save failed: %v", err)
	}

	loaded, err := LoadFromFile(path)
	if err != nil {
		t.Fatalf("load failed: %v", err)
	}

	if len(loaded.Blocks) != len(c.Blocks) {
		t.Fatalf("expected %d blocks, got %d", len(c.Blocks), len(loaded.Blocks))
	}
	if loaded.Ledger.Balance("alice") != c.Ledger.Balance("alice") {
		t.Fatalf("expected alice balance %v, got %v", c.Ledger.Balance("alice"), loaded.Ledger.Balance("alice"))
	}
	if loaded.Ledger.Balance("bob") != c.Ledger.Balance("bob") {
		t.Fatalf("expected bob balance %v, got %v", c.Ledger.Balance("bob"), loaded.Ledger.Balance("bob"))
	}

	result := loaded.Validate()
	if !result.Valid {
		t.Fatalf("expected loaded chain to validate, got: %s", result.Reason)
	}
}

func TestFileExists(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "chain.json")

	if FileExists(path) {
		t.Fatal("expected file to not exist yet")
	}

	if err := os.WriteFile(path, []byte("{}"), 0644); err != nil {
		t.Fatalf("setup write failed: %v", err)
	}

	if !FileExists(path) {
		t.Fatal("expected file to exist after writing")
	}
}
