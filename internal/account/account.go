package account

import (
	"fmt"

	"github.com/chibuezefelix/ledgerlab/internal/money"
)

// Account is an entity: it has an identity and its balance changes over
// time, so its methods use pointer receivers. Money is a value: it never
// changes, so its methods use value receivers.

type Account struct {
	ID      string
	Owner   string
	Balance money.Money
}

func New(id, owner, currency string) Account {
	return Account{ID: id, Owner: owner, Balance: money.New(0, currency)}
}

func (a *Account) Deposit(m money.Money) error {
	if m.Amount <= 0 {
		return fmt.Errorf(" account %s must have a positive value %v", a.ID, m)
	}
	balance, err := a.Balance.Add(m)
	if err != nil {
		return fmt.Errorf("account: Deposit operation on %s failed for value %v : %w", a.ID, m, err)
	}
	a.Balance = balance
	return nil
}

func (a *Account) Withdraw(amt money.Money) error {
	// check the amount is +ve return err
	if amt.Amount <= 0 {
		return fmt.Errorf(" account %s must have a positive value %v", a.ID, amt)
	}
	// // check the amount `amt` + charges + tax is less than the bal in the account , else return err
	// if amt.Amount > a.Balance.Amount {
	// 	return fmt.Errorf("account Insufficient funds %s, withdrawal of %d failed", a.ID, amt.Amount)
	// }
	balance, err := a.Balance.Sub(amt)
	if err != nil {
		return fmt.Errorf("account: Withdrawal of %q:%w", a.ID, err)
	}
	if balance.IsNegative() {
		return fmt.Errorf("account :%s Insufficient funds requested %s, %s", a.ID, a.Balance,amt)
	}
	a.Balance = balance
	return nil
}

func (a *Account) Summary() string {
	return fmt.Sprintf("%s (%s): %s", a.ID, a.Owner, a.Balance)
}
