package main

import "fmt"

type transformFn func(int) int

// functions as values/parameters for other functions
func main()  {
	numsSlice := []int {1,2,3,4}


	doubled := transformNumbers(&numsSlice,double)
	tripled := transformNumbers(&numsSlice, triple)

	fmt.Println(doubled)
	fmt.Println(tripled)

	fmt.Println(factorial(1))


	double := createTransformer(2)
	triple := createTransformer(3)

	sum := sumup(1,10,14,15)

	fmt.Println(sum)

	numbers := [] int {1,2,3}

	doubledTransformed := transformNumbers(&numbers, double)

	tripledTransformed := transformNumbers(&numbers, triple)

	fmt.Println(doubledTransformed)
	fmt.Println(tripledTransformed)
}



	func transformNumbers(numSlice *[]int, transform transformFn)[]int {
		dNumbers := []int{}
		for _, val := range *numSlice {
			dNumbers = append(dNumbers, transform(val))
		}

		return dNumbers
	}


	
	func double(num int) int {
		return num * 2
	}


	func triple(num int) int {
		return num * 3
	}

	func createTransformer(factor int) func(int)int {

			return func(num int) int {
				return num * factor
			}

	}

	

	// recursion

	func factorial (number int) int {
		if number <= 1 {
			return 1
		}
		return number * factorial(number - 1)
	}


	func sumup(numbers ...int) int {
		sum := 0

		for _, value := range numbers {
			sum += value
		}

		return sum
	}
	