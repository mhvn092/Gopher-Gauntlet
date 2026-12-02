package structs_methods_and_embedding

import (
	"errors"
	"testing"
)

func TestBankAccountAndMethodValues(t *testing.T) {
	var nilAcct *BankAccount
	if nilAcct.Balance() != 0 {
		t.Fatalf("nil Balance() != 0")
	}

	acct := NewBankAccount("Ada", 1000)
	// Method value `acct.Deposit` binds receiver `acct`
	ApplyOps([]func(int64){acct.Deposit, acct.Deposit}, []int64{250, -50})
	if acct.Balance() != 1250 {
		t.Fatalf("Balance() = %d, want 1250", acct.Balance())
	}
	if err := acct.Withdraw(2000); !errors.Is(err, ErrInsufficientFunds) {
		t.Fatalf("expected ErrInsufficientFunds, got %v", err)
	}
	if err := acct.Withdraw(250); err != nil || acct.Balance() != 1000 {
		t.Fatalf("withdraw failed: err=%v bal=%d", err, acct.Balance())
	}
}

func TestEmbeddingShadowing(t *testing.T) {
	u := UserRecord{Auditable: Auditable{CreatedBy: "sys"}, Username: "gopher"}
	if u.CreatedBy != "sys" {
		t.Fatalf("promoted field missing")
	}
	if u.Describe() != "user:gopher (audit:sys)" || u.Auditable.Describe() != "audit:sys" {
		t.Fatalf("Describe mismatch: %q", u.Describe())
	}
}
