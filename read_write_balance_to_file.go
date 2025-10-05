package main

import (
	"errors"
	"fmt"
	"os"
	"strconv"
)

// /Save Balance to file

func writeBalanceOnFile(balance float64) {
	balanceText := fmt.Sprint(balance)
	os.WriteFile(balanceFileName, []byte(balanceText), 0644)
}

// / Get Balance from the file

func readBalanceFromFile() (float64, error) {
	dataInByteFormat, err := os.ReadFile(balanceFileName)

	///Error Check for "BalanceFileName"
	if err != nil {
		return 0, errors.New("could not find the file that contain balance")
	}
	dataInStringFormat := string(dataInByteFormat)
	dataInFloatFormat, err := strconv.ParseFloat(dataInStringFormat, 64)

	///Error check for "dataInsTringFormat to data in Float Format"
	if err != nil {
		return 0, errors.New("could not convert data in float format from string format")
	}
	return dataInFloatFormat, nil

}
