package main

import "fmt"

// /Deposit Money
func depositMoney(availableBalance, depositAmount float64) {

	fmt.Println()

	fmt.Println("You Selected : 2. Deposit money")
	fmt.Print("Enter amount : ")
	fmt.Scan(&depositAmount)

	if depositAmount > 0 {
		availableBalance = availableBalance + depositAmount
		writeBalanceOnFile(availableBalance)
		fmt.Println("Successfully added amount to your account!")
		fmt.Println("Your Current balance is : ", availableBalance)
		fmt.Println()
		return
	} else {
		fmt.Println("Deposit amount must be greater than : 0")
		fmt.Println()
		return
	}

}
