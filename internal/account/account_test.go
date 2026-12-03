package account

import (
	"testing"

	"github.com/chibuezefelix/ledgerlab/internal/money"
)

func TestSummary(t *testing.T) {
	acc := Account{
		ID: "ACC-001", Owner: "Chi Felix", Balance: money.Money{
			Amount:   500000,
			Currency: "NGN",
		},
	}

	got := acc.Summary()
	want := "ACC-001 (Chi Felix): NGN 5,000.00"
	if got != want {
		t.Errorf("Summary() = %q %q", got, want)
	}
}

func TestWithdrawalAndDeposit(t *testing.T) {
	// test acct
	a := New("acc-1", "Felix ODG", "NGN")
	if err := a.Deposit(money.New(20000, "NGN")); err != nil {
		t.Errorf("Deposit: Failed to deposit %q", err)
	}

	if err := a.Withdraw(money.New(15000, "NGN")); err != nil {
		t.Errorf("Withdrawal: Failed to withdraw %q", err)
	}
	if want, got := a.Summary(), "acc-1 (Felix ODG): NGN 50.00"; got != want {
		t.Errorf("Summary: Failed  want= %q vs got= %s", want, got)
	}
}

func TestWithdrawRefusesOverdraft(t *testing.T) {
	a := New("acc-1", "Felix ODG", "NGN")

	if err := a.Withdraw(money.New(150, "NGN")); err == nil {
		t.Fatal("Withdrawal: overdraft succeeded, want and error")
	}
	if !a.Balance.IsZero() {
		t.Errorf("Balanced changed after withdrawal to  %q,", a.Balance)
	}
}

func TestCopyRef(t *testing.T) {
	z := New("zcc-1", "(zcrest school)", "NGN")

	y := z
	if err := y.Deposit(money.New(100, "NGN")); err != nil {
		t.Errorf("Fatal Error %s", err)
	}

	if !z.Balance.IsZero() {
		t.Errorf("Fatal Error value changed of z=%s by copy y=%q ", z.Balance, y.Balance)
	}

	x := &z // pointer to z
	if err := x.Deposit(money.New(150, "NGN")); err != nil {
		t.Errorf("Fatal Error %s", err)
	}
	// if z.Balance.IsZero() {
	// 	t.Errorf("Fatal Error value  didnt changed of z=%s by copy x=%q ", z.Balance, x.Balance)
	// }

	if z.Balance.Amount == 0 {
		t.Errorf(" z.balance = %s want NGN 150 ", z.Balance)
	}
}
