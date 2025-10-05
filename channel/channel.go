package main

import (
	"fmt"
)

func sum(num chan int, digit1 int, digit2 int) {
	digitSum := digit1 + digit2

	num <- digitSum
}

func main() {

	fmt.Println("channel")

	result := make(chan int)

	go sum(result, 43, 5)

	res := <-result
	fmt.Println("Result : ", res)
}
