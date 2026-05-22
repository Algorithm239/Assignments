package main

import "fmt"

var pointMe int

func Pointers() {
	number_slide := &pointMe
	fmt.Println(number_slide)
	fmt.Println(*number_slide)
	newNumber := 10
	fmt.Println(&newNumber)
	var noob int
	last_number := &noob
	fmt.Println(last_number)

	newemptystring := "_"
	emptyStringPointer := &newemptystring
	fmt.Println(emptyStringPointer)
	fmt.Println(*emptyStringPointer)
}
