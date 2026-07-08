package ledger

import (
	"strings"

	"toyblockchain/internal/tx"
)

// Ledger tracks account balances derived from applied transactions.
type Ledger struct {
	balances map[string]float64
}

// New creates an empty ledger.
func New() *Ledger {
	return &Ledger{balances: make(map[string]float64)}
}

// isCoinbase reports whether a sender name refers to the coinbase account,
// case-insensitively, so "COINBASE", "coinbase", "Coinbase" all work.
func isCoinbase(sender string) bool {
	return strings.EqualFold(sender, tx.CoinbaseSender)
}

// Balance returns the current balance for an account (0 if unknown).
func (l *Ledger) Balance(account string) float64 {
	return l.balances[account]
}

// Balances returns a copy of all known account balances, so callers can
// display them without risking mutation of the ledger's internal state.
func (l *Ledger) Balances() map[string]float64 {
	out := make(map[string]float64, len(l.balances))
	for k, v := range l.balances {
		out[k] = v
	}
	return out
}

// CanApply reports whether a transaction is affordable given current
// balances. Coinbase transactions (minting) are always affordable.
func (l *Ledger) CanApply(t tx.Transaction) bool {
	if isCoinbase(t.Sender) {
		return true
	}
	return l.balances[t.Sender] >= t.Amount
}

// Apply applies a transaction's effect to balances. Callers must check
// CanApply (and t.Validate()) first — Apply does not re-check.
func (l *Ledger) Apply(t tx.Transaction) {
	if !isCoinbase(t.Sender) {
		l.balances[t.Sender] -= t.Amount
	}
	l.balances[t.Recipient] += t.Amount
}
