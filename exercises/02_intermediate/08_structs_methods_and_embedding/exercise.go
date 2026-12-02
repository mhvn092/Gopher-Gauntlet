// Package structs_methods_and_embedding covers value vs pointer receivers,
// nil-pointer receiver methods, method values (`acct.Deposit`), and struct embedding.
package structs_methods_and_embedding

import (
	"errors"
	"fmt"
)

var ErrInsufficientFunds = errors.New("insufficient funds")

type BankAccount struct {
	Owner   string
	balance int64
}

func NewBankAccount(owner string, initialCents int64) *BankAccount {
	return &BankAccount{Owner: owner, balance: initialCents}
}

func (b *BankAccount) Balance() int64 {
	if b == nil {
		return 0
	}
	return b.balance
}

func (b *BankAccount) Deposit(amountCents int64) {
	if b == nil || amountCents <= 0 {
		return
	}
	b.balance += amountCents
}

func (b *BankAccount) Withdraw(amountCents int64) error {
	if b == nil || amountCents <= 0 || b.balance < amountCents {
		return ErrInsufficientFunds
	}
	b.balance -= amountCents
	return nil
}

// ApplyOps executes each bound method value / operation against the account.
func ApplyOps(ops []func(int64), amounts []int64) {
	n := min(len(ops), len(amounts))
	for i := range n {
		ops[i](amounts[i])
	}
}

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

func (u UserRecord) Describe() string {
	return fmt.Sprintf("user:%s (%s)", u.Username, u.Auditable.Describe())
}
