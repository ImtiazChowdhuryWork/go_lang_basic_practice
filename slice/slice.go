package main

import "fmt"

func main() {
	/*
		A Slice contains 3 things,
		-> Pointer
		-> Length
		-> Capacity
	*/
	/*
		Types of Slice :
		-> Slice from an Existing Array
		-> Slice from another Slice
		-> Slice Literal
		-> Slice with Make() function
		-> Empty Slice or Nil Slice
	*/
	fmt.Println("Slice")

	var arra1 [5]int
	fmt.Println("Array 1 : ", arra1)

	arra2 := [5]int{}
	fmt.Println("Array 2 : ", arra2)

	arr3 := [6]string{"This", "is", "a", "Go", "interview", "question"}
	fmt.Println("Array 3 : ", arr3)
	fmt.Println()

	///Here "s" is a slice
	s := arr3[1:4]

	fmt.Println("Slice : ", s)

	///Here Slice "s" : "is", "a", "Go"
	fmt.Println("Slice Length : ", len(s))
	fmt.Println("Slice Capacity : ", cap(s))

	fmt.Println()

	///We can make slice from another slice
	s1 := s[1:2]

	///Here Slice "s1" : "a"

	fmt.Println("S1 Slice contains the value from Slice -> s :", s1)
	fmt.Println("Slice Length : ", len(s1))
	fmt.Println("Slice Capacity : ", cap(s1))

	///Slice Litarel
	s4 := []int{1, 2, 3, 4}
	fmt.Println("Slice Litarel : ", s4)

	///Slice with "Make()" function
	s5 := make([]int, 3, 5)

	s5[0] = 55
	s5[1] = 50
	fmt.Println("Slice with Make function : ", s5)
	fmt.Println("Slice length : ", len(s5))
	fmt.Println("Slice Capacity : ", cap(s5))

	///Empty Slice or Nil Slice
	var s6 []int

	s6 = append(s6, 1, 22, 44)
	fmt.Println("Empty or Nil Slice : ", s6)
	fmt.Println("Empty Slice Length : ", len(s6))
	fmt.Println("Empty Slice Capacity : ", cap(s6))

}
