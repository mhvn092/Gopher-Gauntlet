// Package structs_and_embedding explores value vs pointer receivers,
// nil-pointer receiver methods, and Go struct embedding (composition, not inheritance).
//
// Syntax refresher:
//   - Value receiver `(a Account)` gets a copy; pointer receiver `(a *Account)` can mutate.
//   - A pointer method CAN be called on a `nil` pointer (`var n *Node = nil; n.Len()`).
//   - Embedding `Base` inside `Service` promotes `Base`'s fields and methods,
//     but `Base`'s methods still see `*Base` as their receiver, NOT `*Service`.
package structs_and_embedding

import (
	"errors"
	"fmt"
)

var ErrInsufficientFunds = errors.New("insufficient funds")

// BankAccount holds an owner name and balance in cents.
type BankAccount struct {
	Owner   string
	balance int64
}

// NewBankAccount creates a BankAccount with an initial balance.
func NewBankAccount(owner string, initialCents int64) *BankAccount {
	return &BankAccount{Owner: owner, balance: initialCents}
}

// Balance returns the current balance in cents.
// If b is nil, it returns 0 safely instead of panicking.
func (b *BankAccount) Balance() int64 {
	if b == nil {
		return 0
	}
	return b.balance
}

// Deposit adds amountCents (> 0) to the balance. Ignore non-positive amounts.
func (b *BankAccount) Deposit(amountCents int64) {
	if b == nil || amountCents <= 0 {
		return
	}
	b.balance += amountCents
}

// Withdraw subtracts amountCents if amountCents > 0 and balance >= amountCents.
// Otherwise returns ErrInsufficientFunds (or error if amountCents <= 0).
func (b *BankAccount) Withdraw(amountCents int64) error {
	if b == nil || amountCents <= 0 || b.balance < amountCents {
		return ErrInsufficientFunds
	}
	b.balance -= amountCents
	return nil
}

// Auditable is embedded into UserRecord to demonstrate promoted fields & method shadowing.
type Auditable struct {
	CreatedBy string
}

func (a Auditable) Describe() string {
	return fmt.Sprintf("audit:%s", a.CreatedBy)
}

type UserRecord struct {
	Auditable
	Username string
}

// Describe shadows Auditable.Describe while also delegating to u.Auditable.Describe().
// Must return: "user:<Username> (<audit description>)".
func (u UserRecord) Describe() string {
	return fmt.Sprintf("user:%s (%s)", u.Username, u.Auditable.Describe())
}
