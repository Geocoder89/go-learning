package main

import "fmt"

type floatMap map[string] float64


func (m floatMap) output() {
	fmt.Println(m)
}

func main() {
	userNames := []string{}

	// userNames := make([]string, 2)


	userNames = append(userNames, "Max")
	userNames = append(userNames,"Manuel")
	
	courseRatings := make(floatMap,3)
	courseRatings["go"] = 4.7
	courseRatings["react"] = 4.8
	courseRatings.output()
	fmt.Println(userNames)


	// for loops in a map
	for key, val := range courseRatings {
		fmt.Println("key",key)
		fmt.Println("val",val)
	}


	// for loops in a slice
	for index, value := range(userNames) {
	fmt.Println("Index",index)
	fmt.Println("value",value)
	}
}
