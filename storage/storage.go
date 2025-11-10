package storage

import (
	"fmt"
	"sort"

	"github.com/KeithMuwanguzi/Leaner/models"
)

type BankStorage struct {
	banks map[string]*models.Bank
}

func NewBankStorage() *BankStorage {
	return &BankStorage{
		banks: make(map[string]*models.Bank),
	}
}

func (storage *BankStorage) AddBank(bank *models.Bank) error {
	if bank == nil {
		return fmt.Errorf("bank cannot be nil")
	}
	if _, exists := storage.banks[bank.Code()]; exists {
		return fmt.Errorf("bank with code %s already exists", bank.Code())
	}
	storage.banks[bank.Code()] = bank
	return nil
}

func (storage *BankStorage) GetBank(code string) (*models.Bank, bool) {
	bank, ok := storage.banks[code]
	return bank, ok
}

func (storage *BankStorage) Banks() []*models.Bank {
	results := make([]*models.Bank, 0, len(storage.banks))
	for _, bank := range storage.banks {
		results = append(results, bank)
	}
	sort.Slice(results, func(i, j int) bool {
		return results[i].Code() < results[j].Code()
	})
	return results
}

func (storage *BankStorage) Summary(code string) string {
	bank, ok := storage.banks[code]
	if !ok {
		return fmt.Sprintf("bank with code %s not found", code)
	}
	return fmt.Sprintf("[%s] %s (accounts: %d)", bank.Code(), bank.Name(), len(bank.Accounts()))
}
