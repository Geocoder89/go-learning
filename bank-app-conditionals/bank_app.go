package main
import (
	"fmt"
	"github.com/geocoder89/bank-app/fileops"
)

const accountBalanceFile = "balance.txt"



func main() {

	var accountBalance, err = fileops.ReadBalanceFromFile(accountBalanceFile)

	if err != nil {
		fmt.Println("ERROR")
		fmt.Println(err)
		fmt.Println("------------")
	}
	var deposit float64
	var withdrawal float64

	fmt.Println("Welcome to the bank app")
	for  {
	
	presentOptions()

	var choice int

	fmt.Print("Your choice:")
	fmt.Scan(&choice)

	// wantsCheckBalance := choice == 1

	switch choice {
	case 1:
		fmt.Println("your balance is",accountBalance)
		fileops.ReadBalanceFromFile(accountBalanceFile)
	case 2:
		fmt.Print("Your deposit: ")

		fmt.Scan(&deposit)

		if deposit <= 0 {
			fmt.Println("Invalid amount. Must be greater than zero.")
			continue
		}
		accountBalance += deposit

		fmt.Println("Balanced updated! New amount: ", accountBalance)
		fileops.WriteBalanceToFile(accountBalance, accountBalanceFile)

	case 3:
		fmt.Print("Your withdrawal amount: ")
		fmt.Scan(&withdrawal)

		if withdrawal <= 0 {
			fmt.Println("Invalid amount. Must be greater than zero.")
			continue
		}

		if withdrawal > accountBalance {
			fmt.Println("Invalid amount. You cannot withdraw more than what you have")
			return
		}

	


		accountBalance -= withdrawal
		fmt.Println("Balanced updated! New amount: ", accountBalance)
		fileops.WriteBalanceToFile(accountBalance,accountBalanceFile)

	default:
		fmt.Println("Goodbye")
		fmt.Println("Thanks for choosing our bank.")
		return
		// break
	}

	}

	
}


