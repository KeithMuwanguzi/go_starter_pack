package main

import (
	"fmt"

	"github.com/KeithMuwanguzi/Leaner/helpers"
	"github.com/KeithMuwanguzi/Leaner/models"
	"github.com/KeithMuwanguzi/Leaner/storage"
)

const divider = "------------------------------------------------------------"

func main() {
	bankStorage := storage.NewBankStorage()
	showBanner()
	mainMenu(bankStorage)
}

func showBanner() {
	fmt.Println(divider)
	fmt.Println("      GLOBAL BANK MANAGEMENT CONSOLE")
	fmt.Println(divider)
}

func mainMenu(bankStorage *storage.BankStorage) {
	for {
		printDivider()
		fmt.Println("Main Menu")
		printDivider()
		fmt.Println("1) Create a bank")
		fmt.Println("2) List banks")
		fmt.Println("3) Manage a bank")
		fmt.Println("4) Exit")

		option := helpers.GetStringsLong("your option:")
		switch option {
		case "1":
			handleCreateBank(bankStorage)
		case "2":
			handleListBanks(bankStorage)
		case "3":
			handleManageBank(bankStorage)
		case "4":
			fmt.Println("Thank you for using the system. Goodbye!")
			return
		default:
			fmt.Println("Unknown option. Please choose 1, 2, 3 or 4.")
		}
	}
}

func handleCreateBank(bankStorage *storage.BankStorage) {
	printDivider()
	fmt.Println("Create Bank")
	printDivider()

	name := helpers.GetStringsLong("bank name:")
	code := helpers.GetStringsLong("bank code:")
	bank, err := models.NewBank(name, code)
	if err != nil {
		fmt.Println("Could not create bank:", err)
		return
	}
	if err := bankStorage.AddBank(bank); err != nil {
		fmt.Println("Could not add bank:", err)
		return
	}
	fmt.Printf("Bank [%s] %s created successfully.\n", bank.Code(), bank.Name())
}

func handleListBanks(bankStorage *storage.BankStorage) {
	printDivider()
	fmt.Println("Registered Banks")
	printDivider()

	banks := bankStorage.Banks()
	if len(banks) == 0 {
		fmt.Println("No banks registered yet. Create one from the main menu.")
		return
	}

	fmt.Printf("%-10s %-25s %-10s\n", "Code", "Name", "Accounts")
	for _, bank := range banks {
		fmt.Printf("%-10s %-25s %10d\n", bank.Code(), bank.Name(), len(bank.Accounts()))
	}
}

func handleManageBank(bankStorage *storage.BankStorage) {
	if len(bankStorage.Banks()) == 0 {
		fmt.Println("No banks available. Create a bank first.")
		return
	}

	code := helpers.GetStringsLong("bank code to manage:")
	bank, found := bankStorage.GetBank(code)
	if !found {
		fmt.Printf("Bank with code %s not found.\n", code)
		return
	}

	manageBankMenu(bank)
}

func manageBankMenu(bank *models.Bank) {
	for {
		printDivider()
		fmt.Printf("Managing Bank [%s] %s\n", bank.Code(), bank.Name())
		printDivider()
		fmt.Println("1) View bank summary")
		fmt.Println("2) Create bank account")
		fmt.Println("3) Manage an account")
		fmt.Println("4) Back to main menu")

		option := helpers.GetStringsLong("your option:")

		switch option {
		case "1":
			showBankSummary(bank)
		case "2":
			handleCreateAccount(bank)
		case "3":
			handleAccountTransactions(bank)
		case "4":
			return
		default:
			fmt.Println("Unknown option. Please choose 1, 2, 3 or 4.")
		}
	}
}

func showBankSummary(bank *models.Bank) {
	printDivider()
	fmt.Printf("Bank [%s] %s - Accounts: %d\n", bank.Code(), bank.Name(), len(bank.Accounts()))
	printDivider()

	if len(bank.Accounts()) == 0 {
		fmt.Println("This bank has no accounts yet.")
		return
	}

	fmt.Printf("%-20s %-15s %15s\n", "Account Name", "Account Number", "Balance")
	for _, account := range bank.Accounts() {
		fmt.Printf("%-20s %-15s %15.2f\n", account.GetAccountName(), account.GetAccountNumber(), account.Balance())
	}
}

func handleCreateAccount(bank *models.Bank) {
	printDivider()
	fmt.Printf("Create Account for [%s] %s\n", bank.Code(), bank.Name())
	printDivider()

	name := helpers.GetStringsLong("account name:")
	number := helpers.GetStringsLong("account number:")

	account, err := models.NewBankAccount(name, number)
	if err != nil {
		fmt.Println("Could not create account:", err)
		return
	}
	if err := bank.AddAccount(account); err != nil {
		fmt.Println("Could not add account:", err)
		return
	}
	fmt.Printf("Account %s created successfully.\n", account.GetAccountNumber())
}

func handleAccountTransactions(bank *models.Bank) {
	if len(bank.Accounts()) == 0 {
		fmt.Println("No accounts available. Create an account first.")
		return
	}

	number := helpers.GetStringsLong("account number to manage:")
	account, found := bank.GetAccount(number)
	if !found {
		fmt.Printf("Account with number %s not found.\n", number)
		return
	}

	manageAccountMenu(account)
}

func manageAccountMenu(account *models.BankAccount) {
	for {
		printDivider()
		fmt.Printf("Account: %s (%s)\n", account.GetAccountName(), account.GetAccountNumber())
		fmt.Printf("Current balance: %.2f\n", account.Balance())
		printDivider()
		fmt.Println("1) Deposit")
		fmt.Println("2) Withdraw")
		fmt.Println("3) Back to previous menu")

		option := helpers.GetStringsLong("your option:")

		switch option {
		case "1":
			amount := helpers.GetFloat64("deposit amount:")
			if err := account.Credit(amount); err != nil {
				fmt.Println("Could not deposit:", err)
				continue
			}
			fmt.Printf("Deposited %.2f successfully.\n", amount)
		case "2":
			amount := helpers.GetFloat64("withdraw amount:")
			if err := account.Debit(amount); err != nil {
				fmt.Println("Could not withdraw:", err)
				continue
			}
			fmt.Printf("Withdrew %.2f successfully.\n", amount)
		case "3":
			return
		default:
			fmt.Println("Unknown option. Please choose 1, 2 or 3.")
		}
	}
}

func printDivider() {
	fmt.Println(divider)
}
