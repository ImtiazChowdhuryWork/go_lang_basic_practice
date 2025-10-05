package main

import "fmt"

type User struct {
	name   string
	age    int
	salary int
}

func userDetails(usr *User) {
	fmt.Println("Name : ", usr.name)
	fmt.Println("Age : ", usr.age)
	fmt.Println("Salary : ", usr.salary)
}

func main() {
	fmt.Println("Pointer")

	age := 30

	ageAddressInRam := &age

	fmt.Println("Age Address : ", ageAddressInRam)
	fmt.Println("Value at the address : ", *ageAddressInRam)

	*ageAddressInRam = 40

	fmt.Println("Changed Value at the address : ", *ageAddressInRam)

	user1 := User{
		name:   "Imtiaz Chowdhury",
		age:    26,
		salary: 398350943,
	}

	user2 := User{
		name:   "Iram Majumdar",
		age:    24,
		salary: 2837493893754,
	}

	userDetails(&user1)
	fmt.Println()
	userDetails(&user2)

}
