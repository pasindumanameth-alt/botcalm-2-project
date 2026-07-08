package tx

import (
	"errors"
	"fmt"
)

// ErrNonPositiveAmount is returned when a transaction amount is zero or negative.
var ErrNonPositiveAmount = errors.New("transaction amount must be positive")

// ErrInsufficientBalance is returned when the sender cannot cover the amount.
var ErrInsufficientBalance = errors.New("insufficient balance")

// CoinbaseSender marks a transaction that mints new funds (no real sender).
const CoinbaseSender = "COINBASE"

// Transaction is a simple transfer of value from one account to another.
type Transaction struct {
	Sender    string  `json:"sender"`
	Recipient string  `json:"recipient"`
	Amount    float64 `json:"amount"`
}

// Validate checks the transaction is well-formed in isolation
// (amount must be positive). It does NOT check balances — that's
// the ledger's job, since it requires chain state.
func (t Transaction) Validate() error {
	if t.Amount <= 0 {
		return fmt.Errorf("%w: got %v", ErrNonPositiveAmount, t.Amount)
	}
	return nil
}

// String gives a stable, human-readable form, also used for hashing.
func (t Transaction) String() string {
	return fmt.Sprintf("%s->%s:%v", t.Sender, t.Recipient, t.Amount)
}
