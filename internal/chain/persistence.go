package chain

import (
	"encoding/json"
	"os"

	"toyblockchain/internal/block"
	"toyblockchain/internal/ledger"
	"toyblockchain/internal/tx"
)

// persistedChain is the on-disk representation. Ledger is deliberately
// excluded: it's derived from Blocks and rebuilt on load. Pending IS
// persisted, since each CLI invocation is a separate process and the
// mempool must survive between commands.
type persistedChain struct {
	Blocks     []*block.Block   `json:"blocks"`
	Difficulty int              `json:"difficulty"`
	Pending    []tx.Transaction `json:"pending"`
}

// SaveToFile writes the chain's blocks, difficulty, and pending pool to
// path as JSON.
func (c *Chain) SaveToFile(path string) error {
	p := persistedChain{
		Blocks:     c.Blocks,
		Difficulty: c.Difficulty,
		Pending:    c.Pending,
	}
	data, err := json.MarshalIndent(p, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, data, 0644)
}

// LoadFromFile reads a chain from path and rebuilds its ledger by replaying
// every transaction in every mined block, in order, from genesis onward.
// The pending pool is restored as-is (it was already validated when queued).
func LoadFromFile(path string) (*Chain, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}

	var p persistedChain
	if err := json.Unmarshal(data, &p); err != nil {
		return nil, err
	}

	c := &Chain{
		Blocks:     p.Blocks,
		Difficulty: p.Difficulty,
		Ledger:     ledger.New(),
		Pending:    p.Pending,
	}
	if c.Pending == nil {
		c.Pending = []tx.Transaction{}
	}

	for _, b := range c.Blocks {
		for _, t := range b.Transactions {
			c.Ledger.Apply(t)
		}
	}

	return c, nil
}

// FileExists reports whether a chain data file already exists at path.
func FileExists(path string) bool {
	_, err := os.Stat(path)
	return err == nil
}
