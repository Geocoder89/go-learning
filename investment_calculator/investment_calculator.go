package main // tells go it is the main entry point of the project,it makes Golang know where to start from.

import (
	"fmt"
	"math"
)

const inflationRate = 2.5

// main is a function that we are calling for ourselves defined by go, it is the bootstrapping function, the code that defines to go where the program...essentially you should have only one main function to bootstrap the entire program/codebase.
func main(){
	var principal float64
	var years float64
	var expectedReturnRate float64
	outputText("Investment amount: ")
	fmt.Scan(&principal)
	outputText("years: ")
	fmt.Scan(&years)
	outputText("Expected Return rate: ")
	fmt.Scan(&expectedReturnRate)

	

	futureValue, futureRealValue :=calculateFutureValues(principal,expectedReturnRate, years)
	

	formattedFV :=fmt.Sprintf("Future Value: %.1f\n", futureValue)
	formattedRFV := fmt.Sprintf("Future Real value (adjusted for inflation) %.1f\n", futureRealValue)
	fmt.Println("Future Value:", futureValue)
	fmt.Printf("Future value: %.2f\nFuture value(adjusted for inflation): %.2f", futureValue, futureRealValue)

	fmt.Println(formattedFV, formattedRFV)

	


	

}


func outputText(text string) {
	fmt.Println(text)
}

func calculateFutureValues(principal, expectedReturnRate, years float64) (float64, float64) {
futureValue := principal * math.Pow(1 + expectedReturnRate/100, float64(years))
futureRealValue := futureValue/ math.Pow(1 + inflationRate/100, years)

return futureValue, futureRealValue

}