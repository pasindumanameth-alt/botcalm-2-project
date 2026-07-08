package block

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"strings"
	"time"

	"toyblockchain/internal/tx"
)

// Block is a single unit in the chain.
type Block struct {
	Height       int64            `json:"height"`
	Timestamp    int64            `json:"timestamp"`
	Transactions []tx.Transaction `json:"transactions"`
	PrevHash     string           `json:"prev_hash"`
	Nonce        uint64           `json:"nonce"`
	Hash         string           `json:"hash"`
}

// HashInput returns a stable, canonical string representation of the block's
// fields (excluding Hash itself), used as input to the hash function.
// Field order: Height | Timestamp | Transactions | PrevHash | Nonce.
func (b *Block) HashInput() string {
	txPart := ""
	for _, t := range b.Transactions {
		txPart += t.String() + ";"
	}
	return fmt.Sprintf("%d|%d|%s|%s|%d",
		b.Height,
		b.Timestamp,
		txPart,
		b.PrevHash,
		b.Nonce,
	)
}

// ComputeHash returns the SHA-256 hash (hex-encoded) of the block's fields.
// It does NOT mutate b.Hash — callers decide when to set it.
func (b *Block) ComputeHash() string {
	sum := sha256.Sum256([]byte(b.HashInput()))
	return hex.EncodeToString(sum[:])
}

// Mine repeatedly increments the block's nonce until its hash has at least
// `difficulty` leading zero hex digits. It sets b.Hash and b.Nonce on success
// and returns how many attempts it took and how long it took.
func (b *Block) Mine(difficulty int) (attempts uint64, elapsed time.Duration) {
	target := strings.Repeat("0", difficulty)
	start := time.Now()

	var nonce uint64
	for {
		b.Nonce = nonce
		hash := b.ComputeHash()
		attempts++
		if strings.HasPrefix(hash, target) {
			b.Hash = hash
			elapsed = time.Since(start)
			return attempts, elapsed
		}
		nonce++
	}
}
