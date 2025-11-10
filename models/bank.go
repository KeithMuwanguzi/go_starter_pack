package models

import (
	"fmt"
	"sort"
	"strings"
)

type Bank struct {
	name     string
	code     string
	accounts map[string]*BankAccount
}

func NewBank(name, code string) (*Bank, error) {
	name = strings.TrimSpace(name)
	code = strings.TrimSpace(code)
	if name == "" {
		return nil, fmt.Errorf("bank name cannot be empty")
	}
	if code == "" {
		return nil, fmt.Errorf("bank code cannot be empty")
	}
	return &Bank{
		name:     name,
		code:     strings.ToUpper(code),
		accounts: make(map[string]*BankAccount),
	}, nil
}

func (b *Bank) Name() string {
	return b.name
}

func (b *Bank) Code() string {
	return b.code
}

func (b *Bank) AddAccount(account *BankAccount) error {
	if account == nil {
		return fmt.Errorf("account cannot be nil")
	}
	if accountNumber := account.GetAccountNumber(); accountNumber == "" {
		return fmt.Errorf("account number cannot be empty")
	}
	if _, exists := b.accounts[account.GetAccountNumber()]; exists {
		return fmt.Errorf("an account with number %s already exists", account.GetAccountNumber())
	}
	b.accounts[account.GetAccountNumber()] = account
	return nil
}

func (b *Bank) GetAccount(accountNumber string) (*BankAccount, bool) {
	account, ok := b.accounts[accountNumber]
	return account, ok
}

func (b *Bank) Accounts() []*BankAccount {
	results := make([]*BankAccount, 0, len(b.accounts))
	for _, account := range b.accounts {
		results = append(results, account)
	}
	sort.Slice(results, func(i, j int) bool {
		return results[i].GetAccountNumber() < results[j].GetAccountNumber()
	})
	return results
}
