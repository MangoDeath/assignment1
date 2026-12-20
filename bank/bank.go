package bank

import "fmt"

type BankAccount struct {
    AccountNumber string
    HolderName    string
    Balance       float64
    Transactions  []string
}

func (b *BankAccount) Deposit(amount float64) error {
    if amount <= 0 {
        return fmt.Errorf("amount must be greater than zero")
    }

    b.Balance = b.Balance + amount

    transaction := fmt.Sprintf("Deposit: %.2f", amount)
    b.Transactions = append(b.Transactions, transaction)

    return nil
}

func (b *BankAccount) Withdraw(amount float64) error {
    if amount <= 0 {
        return fmt.Errorf("amount must be greater than zero")
    }

    if amount > b.Balance {
        return fmt.Errorf("insufficient balance")
    }

    b.Balance = b.Balance - amount

    transaction := fmt.Sprintf("Withdrawal: %.2f", amount)
    b.Transactions = append(b.Transactions, transaction)

    return nil
}

func (b *BankAccount) GetBalance() float64 {
    return b.Balance
}
