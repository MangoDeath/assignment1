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

func BankMenu(b *BankAccount) {
    for {
        fmt.Println("======= BANK MENU =======")
        fmt.Println("1. Deposit")
        fmt.Println("2. Withdraw")
        fmt.Println("3. Check balance")
        fmt.Println("4. Transaction history")
        fmt.Println("0. Back")

        var choice int

        fmt.Print("Choose an option: ")
        fmt.Scan(&choice)

        switch choice {
        case 1:
            var amount float64

            fmt.Print("Enter amount to deposit: ")
            fmt.Scan(&amount)

            err := b.Deposit(amount)

            if err != nil {
                fmt.Println("Error:", err)
            } else {
                fmt.Println("Deposit successful!")
            }

        case 2:
            var amount float64

            fmt.Print("Enter amount to withdraw: ")
            fmt.Scan(&amount)

            err := b.Withdraw(amount)

            if err != nil {
                fmt.Println("Error:", err)
            } else {
                fmt.Println("Withdrawal successful!")
            }

        case 3:
            fmt.Printf("Balance: %.2f\n", b.GetBalance())

        case 4:
            if len(b.Transactions) == 0 {
                fmt.Println("No transactions")
            } else {
                for _, transaction := range b.Transactions {
                    fmt.Println(transaction)
                }
            }

        case 0:
            return

        default:
            fmt.Println("Invalid choice!")
        }
    }
}