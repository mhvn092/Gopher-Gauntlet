package structs_and_embedding

import (
	"errors"
	"testing"
)

func TestBankAccount(t *testing.T) {
	var nilAcct *BankAccount
	if nilAcct.Balance() != 0 {
		t.Fatalf("nil receiver Balance() = %d, want 0", nilAcct.Balance())
	}

	acct := NewBankAccount("Ada", 1000)
	acct.Deposit(500)
	acct.Deposit(-200) // ignored
	if acct.Balance() != 1500 {
		t.Fatalf("Balance() = %d, want 1500", acct.Balance())
	}

	if err := acct.Withdraw(2000); !errors.Is(err, ErrInsufficientFunds) {
		t.Fatalf("expected ErrInsufficientFunds, got %v", err)
	}
	if err := acct.Withdraw(400); err != nil {
		t.Fatalf("unexpected Withdraw error: %v", err)
	}
	if acct.Balance() != 1100 {
		t.Fatalf("Balance() after withdraw = %d, want 1100", acct.Balance())
	}
}

func TestEmbeddingAndShadowing(t *testing.T) {
	u := UserRecord{
		Auditable: Auditable{CreatedBy: "admin"},
		Username:  "gopher",
	}
	// Promoted field access
	if u.CreatedBy != "admin" {
		t.Fatalf("promoted field CreatedBy = %q, want admin", u.CreatedBy)
	}
	if got := u.Describe(); got != "user:gopher (audit:admin)" {
		t.Fatalf("u.Describe() = %q, want %q", got, "user:gopher (audit:admin)")
	}
	if got := u.Auditable.Describe(); got != "audit:admin" {
		t.Fatalf("u.Auditable.Describe() = %q, want %q", got, "audit:admin")
	}
}
