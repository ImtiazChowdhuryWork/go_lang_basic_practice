package main

import "fmt"

func main() {
	fmt.Println("Arrays")

	var user [5]int
	user[0] = 4
	user[1] = 3

	fmt.Println("User Array : ", user)

	for i := 0; i < len(user); i++ {
		fmt.Println("User : ", user[i])
	}

	var userData = [3]string{"I", "love", "you"}

	for i := 0; i < len(userData); i++ {
		fmt.Println("Data : ", userData[i])
	}

}
