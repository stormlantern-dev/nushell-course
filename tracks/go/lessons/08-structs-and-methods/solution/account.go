package model

import "errors"

// Account is a bank account. Its balance is in cents.
type Account struct {
	owner   string
	balance int
}

// NewAccount returns an account for owner, with balance 0.
func NewAccount(owner string) *Account {
	return &Account{owner: owner}
}

// Owner returns the account owner's name.
func (a *Account) Owner() string {
	return a.owner
}

// Balance returns the balance in cents.
func (a *Account) Balance() int {
	return a.balance
}

// Deposit adds amount to the balance. An amount of 0 or less is an error.
func (a *Account) Deposit(amount int) error {
	if amount <= 0 {
		return errors.New("deposit must be positive")
	}
	a.balance += amount
	return nil
}

// Withdraw takes amount off the balance. An amount of 0 or less, or more
// than the balance, is an error and leaves the balance unchanged.
func (a *Account) Withdraw(amount int) error {
	if amount <= 0 {
		return errors.New("withdrawal must be positive")
	}
	if amount > a.balance {
		return errors.New("insufficient funds")
	}
	a.balance -= amount
	return nil
}
