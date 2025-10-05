package main

import "fmt"

// /Withdraw Money
func withdrawMoney(withdrawAmount, availableBalance float64) {

	fmt.Println()

	fmt.Println("You Selected : 3. Withdraw money")
	fmt.Println("Current available balance : ", availableBalance)

	if availableBalance == 0 {
		fmt.Println("Insufficent fund for withdrawal!")
		return
	} else {
		fmt.Print("Enter amount : ")
		fmt.Scan(&withdrawAmount)

		if withdrawAmount <= availableBalance {

			availableBalance = availableBalance - withdrawAmount
			writeBalanceOnFile(availableBalance)
			fmt.Println("Amount withdrawn successfully!")
			fmt.Println("Your Current balance : ", availableBalance)
			fmt.Println()
			return

		} else {
			fmt.Println("Withdrawal amount must not exceed available balance!")
			fmt.Println()
			return
		}

	}

}
