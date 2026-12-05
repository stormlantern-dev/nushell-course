package model

// Account is a bank account. Its balance is in cents.
type Account struct {
	// Add the fields you need.
}

// NewAccount returns an account for owner, with balance 0.
func NewAccount(owner string) *Account {
	return &Account{}
}

// Owner returns the account owner's name.
func (a *Account) Owner() string {
	return ""
}

// Balance returns the balance in cents.
func (a *Account) Balance() int {
	return 0
}

// Deposit adds amount to the balance. An amount of 0 or less is an error.
func (a *Account) Deposit(amount int) error {
	return nil
}

// Withdraw takes amount off the balance. An amount of 0 or less, or more
// than the balance, is an error and leaves the balance unchanged.
func (a *Account) Withdraw(amount int) error {
	return nil
}
