package main

import "fmt"

type user struct {
	name string
	age  int
	roll string
}

func (usr user) showUserDetails() {
	fmt.Println("User Name : ", usr.name)
	fmt.Println("User Age : ", usr.age)
	fmt.Println("User Roll : ", usr.roll)

}

func main() {

	user1 := user{
		name: "Imtiaz Chowdhury",
		age:  26,
		roll: "Back End Developer",
	}

	user2 := user{
		name: "Iram Majumdar",
		age:  25,
		roll: "Cyber Security Expert",
	}

	user1.showUserDetails()

	fmt.Println()

	user2.showUserDetails()

}
