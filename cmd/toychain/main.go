package main

import (
	"bufio"
	"errors"
	"fmt"
	"os"
	"sort"
	"strconv"
	"strings"
	"time"

	"toyblockchain/internal/chain"
	"toyblockchain/internal/tx"
)

const dataFile = "chain.json"

func main() {
	c := loadOrCreate()
	reader := bufio.NewReader(os.Stdin)

	for {
		printMenu()
		fmt.Print("Choose: ")
		choice := readLine(reader)

		switch choice {
		case "1":
			addTransaction(c, reader)
		case "2":
			mineBlock(c)
		case "3":
			showBlockchain(c)
		case "4":
			showBalances(c)
		case "5":
			validateBlockchain(c)
		case "6":
			showStatistics(c)
		case "7":
			fmt.Println("Goodbye!")
			return
		default:
			fmt.Println("Invalid choice, try again.")
		}
	}
}

func printMenu() {
	fmt.Println("========== TOY BLOCKCHAIN ==========")
	fmt.Println("1. Add Transaction")
	fmt.Println("2. Mine Block")
	fmt.Println("3. Show Blockchain")
	fmt.Println("4. Show Balances")
	fmt.Println("5. Validate Blockchain")
	fmt.Println("6. Show Statistics")
	fmt.Println("7. Exit")
}

// loadOrCreate loads the chain from disk, or creates a fresh one with the
// default difficulty if no data file exists yet.
func loadOrCreate() *chain.Chain {
	if chain.FileExists(dataFile) {
		c, err := chain.LoadFromFile(dataFile)
		if err != nil {
			fmt.Printf("failed to load chain: %v\n", err)
			os.Exit(1)
		}
		return c
	}

	c := chain.NewChain(chain.DefaultDifficulty)
	if err := c.SaveToFile(dataFile); err != nil {
		fmt.Printf("failed to create chain: %v\n", err)
		os.Exit(1)
	}
	return c
}

func readLine(reader *bufio.Reader) string {
	line, _ := reader.ReadString('\n')
	line = strings.TrimRight(line, "\r\n")
	return strings.TrimSpace(line)
}

func addTransaction(c *chain.Chain, reader *bufio.Reader) {
	fmt.Print("Sender: ")
	sender := readLine(reader)

	fmt.Print("Receiver: ")
	recipient := readLine(reader)

	fmt.Print("Amount: ")
	amountStr := readLine(reader)
	amount, err := strconv.ParseFloat(amountStr, 64)
	if err != nil {
		fmt.Println("Transaction Failed: amount must be a valid number")
		return
	}

	t := tx.Transaction{Sender: sender, Recipient: recipient, Amount: amount}
	if err := c.AddTransaction(t); err != nil {
		switch {
		case errors.Is(err, tx.ErrNonPositiveAmount):
			fmt.Println("Transaction Failed: amount must be positive")
		case errors.Is(err, tx.ErrInsufficientBalance):
			fmt.Printf("Transaction Failed: insufficient balance for %s\n", sender)
		default:
			fmt.Printf("Transaction Failed: %v\n", err)
		}
		return
	}

	saveOrWarn(c)
	fmt.Println("Transaction Added Successfully!")
}

func mineBlock(c *chain.Chain) {
	if len(c.Pending) == 0 {
		fmt.Println("No Pending Transactions To Mine!")
		return
	}

	fmt.Println("Mining block...")
	newBlock, attempts, elapsed := c.MineBlock()
	fmt.Println("Block mined successfully!")
	fmt.Printf("  (nonce: %d, attempts: %d, time: %s)\n", newBlock.Nonce, attempts, elapsed)

	saveOrWarn(c)
	fmt.Println("Blockchain saved successfully!")
}

func showBlockchain(c *chain.Chain) {
	fmt.Println("========= BLOCKCHAIN =========")
	for _, b := range c.Blocks {
		fmt.Println("--------------------------------")
		fmt.Printf("Block: %d\n", b.Height)
		fmt.Printf("Timestamp: %s\n", time.Unix(b.Timestamp, 0).Format("2006-01-02 15:04:05"))
		fmt.Printf("Previous Hash: %s\n", b.PrevHash)
		fmt.Printf("Hash: %s\n", b.Hash)
		fmt.Printf("Nonce: %d\n", b.Nonce)
		fmt.Println("Transactions:")
		if len(b.Transactions) == 0 {
			fmt.Println("  No Transactions")
		} else {
			for _, t := range b.Transactions {
				fmt.Printf("  %s -> %s : %.2f\n", t.Sender, t.Recipient, t.Amount)
			}
		}
	}
	fmt.Println("--------------------------------")
}

func showBalances(c *chain.Chain) {
	fmt.Println("========= BALANCES =========")
	balances := c.Ledger.Balances()
	if len(balances) == 0 {
		fmt.Println("No accounts with a balance yet")
		return
	}

	names := make([]string, 0, len(balances))
	for name := range balances {
		names = append(names, name)
	}
	sort.Strings(names)

	for _, name := range names {
		fmt.Printf("%s : %.2f\n", name, balances[name])
	}
}

func validateBlockchain(c *chain.Chain) {
	result := c.Validate()
	if result.Valid {
		fmt.Println("Blockchain is VALID")
		return
	}
	fmt.Println("Blockchain is INVALID")
	fmt.Printf("  First bad block: height %d\n", result.FailedHeight)
	fmt.Printf("  Reason: %s\n", result.Reason)
}

func showStatistics(c *chain.Chain) {
	fmt.Println("========= BLOCKCHAIN STATISTICS =========")
	fmt.Printf("Total Blocks : %d\n", len(c.Blocks))

	var totalTx int
	for _, b := range c.Blocks {
		totalTx += len(b.Transactions)
	}
	fmt.Printf("Total Transactions : %d\n", totalTx)
	fmt.Printf("Pending Transactions: %d\n", len(c.Pending))
	fmt.Printf("Difficulty : %d\n", c.Difficulty)
	fmt.Printf("Latest Block Hash : %s\n", c.LatestBlock().Hash)
}

func saveOrWarn(c *chain.Chain) {
	if err := c.SaveToFile(dataFile); err != nil {
		fmt.Printf("warning: failed to save chain: %v\n", err)
	}
}
