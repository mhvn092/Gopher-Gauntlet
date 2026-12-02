// Package structs_methods_and_embedding covers value vs pointer receivers,
// nil-pointer receiver methods, method values (`acct.Deposit`), and struct embedding.
package structs_methods_and_embedding

import "errors"

var ErrInsufficientFunds = errors.New("insufficient funds")

type BankAccount struct {
	Owner string
	// TODO: add unexported balance int64 field
}

func NewBankAccount(owner string, initialCents int64) *BankAccount {
	// TODO: construct and return *BankAccount
	return nil
}

func (b *BankAccount) Balance() int64 {
	// TODO: return 0 safely if b == nil, otherwise b's balance
	return -1
}

func (b *BankAccount) Deposit(amountCents int64) {
	// TODO: add positive amountCents (ignore <= 0 and nil receiver)
}

func (b *BankAccount) Withdraw(amountCents int64) error {
	// TODO: subtract amountCents if valid and sufficient, else return ErrInsufficientFunds
	return nil
}

// ApplyOps executes each bound method value / operation against its corresponding amount.
func ApplyOps(ops []func(int64), amounts []int64) {
	// TODO: call ops[i](amounts[i]) for i < min(len(ops), len(amounts))
}

type Auditable struct {
	CreatedBy string
}

func (a Auditable) Describe() string {
	// TODO: return "audit:<CreatedBy>"
	return ""
}

type UserRecord struct {
	Auditable
	Username string
}

func (u UserRecord) Describe() string {
	// TODO: return "user:<Username> (<u.Auditable.Describe()>)"
	return ""
}
