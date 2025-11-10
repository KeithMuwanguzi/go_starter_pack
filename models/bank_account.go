package models

import "fmt"

type BankAccount struct {
	accountNumber string
	accountName   string
	balance       float64
}

func NewBankAccount(name, number string) (*BankAccount, error) {
	if name == "" {
		return nil, fmt.Errorf("account name cannot be empty")
	}
	if number == "" {
		return nil, fmt.Errorf("account number cannot be empty")
	}
	return &BankAccount{
		accountNumber: number,
		accountName:   name,
	}, nil
}

func (c *BankAccount) Credit(amount float64) error {
	if amount <= 0 {
		return fmt.Errorf("amount must be positive")
	}
	c.balance += amount
	return nil
}

func (c *BankAccount) Debit(amount float64) error {
	if amount <= 0 {
		return fmt.Errorf("amount must be positive")
	}
	if c.balance < amount {
		return fmt.Errorf("insufficient funds: available %.2f", c.balance)
	}
	c.balance -= amount
	return nil
}

func (c *BankAccount) Balance() float64 {
	return c.balance
}

func (c *BankAccount) GetAccountName() string {
	return c.accountName
}

func (c *BankAccount) GetAccountNumber() string {
	return c.accountNumber
}
