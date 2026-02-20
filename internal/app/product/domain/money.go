package domain

import (
	"fmt"
	"math/big"
)

type Money struct {
	amount *big.Rat
}

func NewMoney(numerator, denominator int64) (*Money, error) {
	if denominator == 0 {
		return nil, ErrInvalidMoney
	}
	r := big.NewRat(numerator, denominator)
	if r.Sign() < 0 {
		return nil, ErrNegativePrice
	}
	return &Money{amount: r}, nil
}

func NewMoneyFromRat(r *big.Rat) *Money {
	return &Money{amount: new(big.Rat).Set(r)}
}

func MustNewMoney(numerator, denominator int64) *Money {
	m, err := NewMoney(numerator, denominator)
	if err != nil {
		panic(err)
	}
	return m
}

func (m *Money) Amount() *big.Rat {
	return new(big.Rat).Set(m.amount)
}

func (m *Money) Numerator() int64 {
	return m.amount.Num().Int64()
}

func (m *Money) Denominator() int64 {
	return m.amount.Denom().Int64()
}

func (m *Money) ApplyDiscount(percent int64) *Money {
	factor := new(big.Rat).Sub(
		big.NewRat(1, 1),
		big.NewRat(percent, 100),
	)
	result := new(big.Rat).Mul(m.amount, factor)
	return NewMoneyFromRat(result)
}

func (m *Money) Equal(other *Money) bool {
	if m == nil || other == nil {
		return m == other
	}
	return m.amount.Cmp(other.amount) == 0
}

func (m *Money) IsZero() bool {
	return m.amount.Sign() == 0
}

func (m *Money) String() string {
	f, _ := m.amount.Float64()
	return fmt.Sprintf("%.2f", f)
}
