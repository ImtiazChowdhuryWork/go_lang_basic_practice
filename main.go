package main

import "fmt"

func main() {

	var selectedOption int
	availableBalance, err := readBalanceFromFile()
	var depositAmount float64
	var withdrawAmount float64

	if err != nil {
		fmt.Println()
		fmt.Println("-------------> Error Started <-------------")
		fmt.Println()

		fmt.Println("ERROR")
		fmt.Println("Your Error : ", err)

		fmt.Println()
		fmt.Println("-------------> Error Closed <-------------")
		fmt.Println()
	}

	for {

		fmt.Println()
		fmt.Println("Welcome to Go Bank!")

		availableOption()
		fmt.Scan(&selectedOption)

		///Check Current Balance
		if selectedOption == 1 {
			balnceCheck(availableBalance)

		} else if selectedOption == 2 {

			///Deposit Money
			depositMoney(availableBalance, depositAmount)
			availableBalance, err = readBalanceFromFile()

			if err != nil {
				fmt.Println()
				fmt.Println("-------------> Error Started <-------------")
				fmt.Println()

				fmt.Println("ERROR")
				fmt.Println("Error reading updated balance! : ", err)

				fmt.Println()
				fmt.Println("-------------> Error Closed <-------------")
				fmt.Println()
			}

		} else if selectedOption == 3 {

			///Withdraw Money
			withdrawMoney(withdrawAmount, availableBalance)
			availableBalance, err = readBalanceFromFile()

			if err != nil {
				fmt.Println()
				fmt.Println("-------------> Error Started <-------------")
				fmt.Println()

				fmt.Println("ERROR")
				fmt.Println("Error reading updated balance! : ", err)

				fmt.Println()
				fmt.Println("-------------> Error Closed <-------------")
				fmt.Println()
			}

		} else if selectedOption == 4 {

			///Exit Application
			fmt.Println("Thank you!")
			break
		} else {

			///Invalid Input
			fmt.Println("Invalid Input!")
		}
	}

}

var balanceFileName string = "balanceFile.txt"
