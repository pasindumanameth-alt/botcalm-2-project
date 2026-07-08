package chain

import (
	"fmt"
	"strings"
	"time"

	"toyblockchain/internal/block"
	"toyblockchain/internal/ledger"
	"toyblockchain/internal/tx"
)

// GenesisPrevHash is the fixed, well-known previous-hash value for block 0.
const GenesisPrevHash = "0000000000000000000000000000000000000000000000000000000000000"

// DefaultDifficulty is used when no difficulty is explicitly configured.
const DefaultDifficulty = 4

// Chain is an append-only sequence of blocks, plus the ledger derived from it.
type Chain struct {
	Blocks     []*block.Block
	Difficulty int
	Ledger     *ledger.Ledger
	Pending    []tx.Transaction // mempool: transactions waiting to be mined
}

// NewGenesisBlock builds the deterministic first block of the chain.
func NewGenesisBlock() *block.Block {
	b := &block.Block{
		Height:       0,
		Timestamp:    0,
		Transactions: []tx.Transaction{},
		PrevHash:     GenesisPrevHash,
		Nonce:        0,
	}
	b.Hash = b.ComputeHash()
	return b
}

// NewChain creates a chain containing only the genesis block and an empty ledger.
func NewChain(difficulty int) *Chain {
	return &Chain{
		Blocks:     []*block.Block{NewGenesisBlock()},
		Difficulty: difficulty,
		Ledger:     ledger.New(),
		Pending:    []tx.Transaction{},
	}
}

// LatestBlock returns the most recently added block.
func (c *Chain) LatestBlock() *block.Block {
	return c.Blocks[len(c.Blocks)-1]
}

// AddTransaction validates a transaction (well-formed + affordable) and,
// if valid, adds it to the pending pool. Coinbase transactions bypass the
// balance check by design (they mint funds).
func (c *Chain) AddTransaction(t tx.Transaction) error {
	if err := t.Validate(); err != nil {
		return err
	}
	if !c.Ledger.CanApply(t) {
		return fmt.Errorf("%w: %s cannot send %v", tx.ErrInsufficientBalance, t.Sender, t.Amount)
	}
	c.Pending = append(c.Pending, t)
	return nil
}

// MineBlock mines a new block from all pending transactions, applies their
// effects to the ledger, appends the block, and clears the pending pool.
// It returns the mined block plus the mining stats (attempts, elapsed time)
// so callers (e.g. the CLI) can display them however they like.
func (c *Chain) MineBlock() (*block.Block, uint64, time.Duration) {
	prev := c.LatestBlock()

	newBlock := &block.Block{
		Height:       prev.Height + 1,
		Timestamp:    time.Now().Unix(),
		Transactions: c.Pending,
		PrevHash:     prev.Hash,
	}

	attempts, elapsed := newBlock.Mine(c.Difficulty)

	for _, t := range newBlock.Transactions {
		c.Ledger.Apply(t)
	}

	c.Blocks = append(c.Blocks, newBlock)
	c.Pending = []tx.Transaction{}
	return newBlock, attempts, elapsed
}

// ValidationResult describes the outcome of validating a chain.
type ValidationResult struct {
	Valid        bool
	FailedHeight int64  // -1 if valid
	Reason       string // empty if valid
}

// Validate walks the entire chain and checks:
//   - each block's stored hash matches a recomputation
//   - each block's PrevHash matches the previous block's actual hash
//   - each block's hash satisfies the proof-of-work target
//   - heights are sequential and timestamps are non-decreasing
//
// It returns as soon as it finds the first problem, so FailedHeight
// always identifies the earliest offending block.
func (c *Chain) Validate() ValidationResult {
	target := strings.Repeat("0", c.Difficulty)

	for i, b := range c.Blocks {
		if b.ComputeHash() != b.Hash {
			return ValidationResult{
				Valid: false, FailedHeight: b.Height,
				Reason: "stored hash does not match recomputed hash (data was altered)",
			}
		}

		if i > 0 {
			prev := c.Blocks[i-1]

			if b.PrevHash != prev.Hash {
				return ValidationResult{
					Valid: false, FailedHeight: b.Height,
					Reason: "prev-hash does not match previous block's hash (chain link broken)",
				}
			}
			if b.Height != prev.Height+1 {
				return ValidationResult{
					Valid: false, FailedHeight: b.Height,
					Reason: "height is not sequential",
				}
			}
			if b.Timestamp < prev.Timestamp {
				return ValidationResult{
					Valid: false, FailedHeight: b.Height,
					Reason: "timestamp is earlier than previous block",
				}
			}
			if !strings.HasPrefix(b.Hash, target) {
				return ValidationResult{
					Valid: false, FailedHeight: b.Height,
					Reason: "hash does not satisfy proof-of-work target",
				}
			}
		}
	}

	return ValidationResult{Valid: true, FailedHeight: -1}
}
