package main


import (
    "fmt"
    "github.com/MangoDeath/assignment1/library"
    "github.com/MangoDeath/assignment1/shapes"
	"github.com/MangoDeath/assignment1/company"
	"github.com/MangoDeath/assignment1/bank"
)

func main() {

	lib := library.NewLibrary()
	comp := company.NewCompany()

	account := bank.BankAccount{
        AccountNumber: "001",
        HolderName:    "User",
        Balance:       0,
    }

	for {
		fmt.Println("=========MAIN MENU============")
		fmt.Println("1. Library ")
		fmt.Println("2. Shapes ")
		fmt.Println("3. Employee Managment")
		fmt.Println("4. Bank Acc Simulation")
		fmt.Println("0. Exit")

		var choice int
		fmt.Scan(&choice)

		switch choice{
		case 1:
			library.LibraryMenu(lib)


		case 2: 
			shapes.ShapesMenu()

		case 3:
			company.CompanyMenu(comp)

		case 4:
		    bank.BankMenu(&account)
		
		case 0:
			return

		default:
    		fmt.Println("Invalid choice!")
		}




	}

}
