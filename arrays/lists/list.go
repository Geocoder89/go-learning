package list

import "fmt"

// Exercise

// Time to practice what you learned!
func main() {
	// 1) Create a new array (!) that contains three hobbies you have
	// 		Output (print) that array in the command line. Done
	hobbies := [3]string{
		"Code programs",
		"Play Video Games",
		"Watch football",
	}

	fmt.Println(hobbies)

	// 2) Also output more data about that array:
	//		- The first element (standalone) Done
	//		- The second and third element combined as a new list
	fmt.Println(hobbies[0])

	slicedHobbies := hobbies[1:3]
	fmt.Println(slicedHobbies)

	// 3) Create a slice based on the first element that contains
	//		the first and second elements.
	//		Create that slice in two different ways (i.e. create two slices in the end)

	firstAndSecondHobbiesSlice := hobbies[0:2]
	firstAndSecondHobbiesSliceTwo := hobbies[:2]
	fmt.Println(firstAndSecondHobbiesSlice)
	fmt.Println(firstAndSecondHobbiesSliceTwo)

	// 4) Re-slice the slice from (3) and change it to contain the second
	//		and last element of the original array. Done
	newSlice := firstAndSecondHobbiesSlice[1:3]

	fmt.Println(newSlice)

	// 5) Create a "dynamic array" that contains your course goals (at least 2 goals) Done
	courseGoals := []string{
		"Learn Go",
		"Write APIs",
		"Learn Microservices",
	}

	fmt.Println(courseGoals)

	// 6) Set the second goal to a different one AND then add a third goal to that existing dynamic array
	courseGoals[1] = "Learn Gin"

	fmt.Println(courseGoals, "course goals after update")

	updatedCourseGoals := append(courseGoals, "Learn Go with Mongodb")

	fmt.Println(updatedCourseGoals)

	// 7) Bonus: Create a "Product" struct with title, id, price and create a
	//		dynamic list of products (at least 2 products).
	//		Then add a third product to the existing list of products.

	type Product struct {
		title string
		id    string
		price float64
	}

	products := []Product{
		{
			"A new book",
			"1",
			9.99,
		},
		{
			"A car",
			"2",
			15.99,
		},
	}
	fmt.Println(products)

	newProducts := append(products, Product{
		"A Computer",
		"3",
		20.99,
	})

	fmt.Println(newProducts)
}

// Dynamic arrays using slices

// func main() {
// 	prices := [] float64{10.99,8.99}

// 	fmt.Println(prices[1])
// 	fmt.Println(prices[0:1])

// 	updatedPrices := append(prices, 6.99)

// 	fmt.Println(updatedPrices,prices)
// }

// func main() {
// 	prices := [4] float64 {
// 		1.0,
// 		2.0,
// 		3.0,
// 		4.0,
// 	}

// 	featuredPrices := prices[1:3]
// 	highlightedPrices := featuredPrices[:1]

// 	fmt.Println(prices[:3])
// 	fmt.Println(prices[1:])
// 	fmt.Println(prices[0:])

// 	fmt.Println("These are the featured prices",featuredPrices)
// 	fmt.Println("These are the highlighted prices", highlightedPrices)

// 	var productNames [4]string = [4]string {"A book"}

// 	fmt.Println(productNames)

// 	fmt.Println(prices[0]) // arrays in go are zero indexed essentially.
// }
