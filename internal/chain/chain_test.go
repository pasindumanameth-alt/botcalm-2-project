package chain

import (
	"testing"

	"toyblockchain/internal/tx"
)

func TestNewChainStartsWithGenesis(t *testing.T) {
	c := NewChain(DefaultDifficulty)

	if len(c.Blocks) != 1 {
		t.Fatalf("expected 1 block, got %d", len(c.Blocks))
	}
	if c.Blocks[0].Height != 0 {
		t.Fatalf("expected genesis height 0, got %d", c.Blocks[0].Height)
	}
	if c.Blocks[0].PrevHash != GenesisPrevHash {
		t.Fatalf("expected genesis prev-hash %s, got %s", GenesisPrevHash, c.Blocks[0].PrevHash)
	}
}

func TestMineBlockLinksToPrevious(t *testing.T) {
	c := NewChain(2) // low difficulty, keeps test fast

	genesis := c.Blocks[0]
	_ = c.AddTransaction(tx.Transaction{Sender: tx.CoinbaseSender, Recipient: "alice", Amount: 100})
	newBlock, attempts, elapsed := c.MineBlock()

	if attempts == 0 {
		t.Fatal("expected at least 1 mining attempt")
	}
	if elapsed < 0 {
		t.Fatal("expected non-negative elapsed time")
	}
	if newBlock.PrevHash != genesis.Hash {
		t.Fatalf("expected new block's prev-hash to equal genesis hash")
	}
	if newBlock.Height != genesis.Height+1 {
		t.Fatalf("expected height %d, got %d", genesis.Height+1, newBlock.Height)
	}
	if len(c.Blocks) != 2 {
		t.Fatalf("expected 2 blocks in chain, got %d", len(c.Blocks))
	}
}

func TestAddTransactionRejectsOverspend(t *testing.T) {
	c := NewChain(2)
	_ = c.AddTransaction(tx.Transaction{Sender: tx.CoinbaseSender, Recipient: "alice", Amount: 100})
	c.MineBlock() // apply coinbase so alice actually has a balance

	err := c.AddTransaction(tx.Transaction{Sender: "alice", Recipient: "bob", Amount: 150})
	if err == nil {
		t.Fatal("expected overspend to be rejected")
	}
	if c.Ledger.Balance("alice") != 100 {
		t.Fatalf("expected balance unchanged at 100, got %v", c.Ledger.Balance("alice"))
	}
}

func TestAddTransactionRejectsNonPositiveAmount(t *testing.T) {
	c := NewChain(2)
	err := c.AddTransaction(tx.Transaction{Sender: "alice", Recipient: "bob", Amount: -5})
	if err == nil {
		t.Fatal("expected non-positive amount to be rejected")
	}
}

func TestValidateHonestChain(t *testing.T) {
	c := NewChain(2)
	_ = c.AddTransaction(tx.Transaction{Sender: tx.CoinbaseSender, Recipient: "alice", Amount: 100})
	c.MineBlock()
	_ = c.AddTransaction(tx.Transaction{Sender: "alice", Recipient: "bob", Amount: 10})
	c.MineBlock()

	result := c.Validate()
	if !result.Valid {
		t.Fatalf("expected honest chain to validate, got: %s", result.Reason)
	}
}

func TestValidateDetectsTampering(t *testing.T) {
	c := NewChain(2)
	_ = c.AddTransaction(tx.Transaction{Sender: tx.CoinbaseSender, Recipient: "alice", Amount: 100})
	c.MineBlock()
	_ = c.AddTransaction(tx.Transaction{Sender: "alice", Recipient: "bob", Amount: 10})
	c.MineBlock()

	result := c.Validate()
	if !result.Valid {
		t.Fatalf("expected honest chain to validate before tampering, got: %s", result.Reason)
	}

	// Tamper with an early block's transaction amount.
	c.Blocks[1].Transactions[0].Amount = 9999

	result = c.Validate()
	if result.Valid {
		t.Fatal("expected tampered chain to fail validation")
	}
	if result.FailedHeight != 1 {
		t.Fatalf("expected failure at height 1, got %d", result.FailedHeight)
	}
	t.Logf("tamper detected: %s", result.Reason)
}
