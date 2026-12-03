package money

import (
	"fmt"
	"strconv"
	"strings"
)

type Money struct {
	Amount   int64
	Currency string // ISO 4217 code such as "NGN" an "USD"
}

// New return amount minor unites of currency
func New(amount int64, currency string) Money {
	return Money{Amount: amount, Currency: currency}
}

func (m Money) Add(other Money) (Money, error) {
	if err := m.checkCurrency(other); err != nil {
		return Money{}, err
	}
	return Money{Amount: m.Amount + other.Amount, Currency: m.Currency}, nil
}

func (m Money) checkCurrency(o Money) error {
	if m.Currency != o.Currency {
		return fmt.Errorf("money: Unmatched currency: %s vs %v", m.Currency, o.Currency)
	}
	return nil
}

func (m Money) IsZero() bool {
	return m.Amount == 0
}

func (m Money) Negate() Money {
	return Money{Amount: -m.Amount, Currency: m.Currency}
}

func (m Money) Sub(other Money) (Money, error) {
	if err := m.checkCurrency(other); err != nil {
		return Money{}, err
	}

	// if other.Amount > m.Amount {
	// 	return Money{}, fmt.Errorf("money: More amount than provided %v VS %s ", other.Amount, m)
	// }
	return Money{Amount: m.Amount - other.Amount, Currency: m.Currency}, nil
}

func (m Money) String() string {
	return m.Currency+ " " + FormatAmount(m.Amount)
}

func (m Money) IsNegative() bool {
	return m.Amount < 0
}

func FormatAmount(minor int64) string {
	sign := ""
	u := uint64(minor)
	if minor < 0 {
		sign = "-"
		u = uint64(-minor)
	}
	whole := strconv.FormatUint(u/100, 10)
	return fmt.Sprintf("%s%s.%02d", sign, groupThousands(whole), u%100)
}

// func unit64(u int64) int64 {}
func groupThousands(digits string) string {
	if len(digits) <= 3 {
		return digits
	}
	var b strings.Builder
	head := len(digits) % 3
	b.WriteString(digits[:head])
	for i := head; i < len(digits); i += 3 {
		if b.Len() > 0 {
			b.WriteByte(',')
		}
		b.WriteString(digits[i : i+3])
	}
	return b.String()
}
