package domain

import (
	"errors"
	"strings"

	"github.com/google/uuid"
)

type Account struct {
	ID       uuid.UUID `json:"id"`
	Name     string    `json:"name"`
	Currency string    `json:"currency"`
}

type Entry struct {
	AccountID uuid.UUID `json:"account_id"`
	Amount    int64     `json:"amount"`
	Currency  string    `json:"currency"`
}

type Transaction struct {
	ID          uuid.UUID `json:"id"`
	Description string    `json:"description,omitempty"`
	Entries     []Entry   `json:"entries,omitempty"`
}

func NormalizeCurrency(s string) string {
	return strings.ToUpper(strings.TrimSpace(s))
}

func ValidateCurrency(s string) bool {
	if len(s) != 3 {
		return false
	}
	for _, r := range s {
		if r < 'A' || r > 'Z' {
			return false
		}
	}
	return true
}

func (t *Transaction) Validate() error {
	if len(t.Entries) < 2 {
		return errors.New("not enough entries")
	}
	cur := NormalizeCurrency(t.Entries[0].Currency)
	var sum int64
	for _, e := range t.Entries {
		if NormalizeCurrency(e.Currency) != cur {
			return errors.New("mixed currencies")
		}
		sum += e.Amount
	}
	if sum != 0 {
		return errors.New("entries not balanced")
	}
	return nil
}
