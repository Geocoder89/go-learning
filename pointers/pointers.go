package main

import "fmt"
func main()  {
	age := 32 // regular variable.

	agePointer := &age

	adultYears := getAdultYears(agePointer)
	fmt.Println("Age:", *agePointer)
	fmt.Println("Age:", adultYears)
}

func getAdultYears(age *int) int {
	return *age - 18
}