package main

import (
	"fmt"
	"os"
	"errors"
)

const finalFile = "report.txt"
func main()  {
	// var revenue float64
	// var expenses float64
	// var taxRate float64





	
revenue, err := outPutValue("Enter your revenue: ")

if err != nil {
	fmt.Println(err)
	return 
}

	// fmt.Scan(&revenue)
expenses, err := outPutValue("Enter your current Expenses: ")

if err != nil {
	fmt.Println(err)
	return 
}
	// fmt.Scan(&expenses)
taxRate, err := outPutValue("Enter the tax rate: ")

if err != nil {
	fmt.Println(err)
	return 
}
	// fmt.Scan(&taxRate)

expensesBeforeTax, profit, ratio :=calculate(revenue,expenses,taxRate)


fmt.Printf("%.2f\n",expensesBeforeTax)
fmt.Printf("%.2f\n", profit)
fmt.Printf("%.2f\n", ratio)

writeValuesToFile(expensesBeforeTax,profit,ratio)



	


	// earningsBeforeTax := revenue - expenses
	// tax := earningsBeforeTax * taxRate
	// profit := earningsBeforeTax - tax
	// profitRatio :=  (profit / revenue)


	// fmt.Println(earningsBeforeTax)
	// fmt.Println(profit)
	// fmt.Println(profitRatio)
}

func outPutValue(text string) (float64, error) {
	var value float64
	fmt.Println(text)
	fmt.Scan(&value)

	if value <=0 {
		return 0,errors.New("Value must be a positive number")
	}

	return value, nil
}


func writeValuesToFile(ebt,profit,ratio float64) {
	results := fmt.Sprintf("EBT %.1f\nProfit: %.1f\nRatio:%.3f\n",ebt,profit,ratio)
	os.WriteFile(finalFile,[]byte(results),0644)
}

func calculate (revenue, expenses, taxRate float64) (float64, float64, float64) {
	earningsBeforeTax := revenue - expenses
	tax := earningsBeforeTax * taxRate
	profit := earningsBeforeTax - tax
	profitRatio :=  (profit / revenue)

	return earningsBeforeTax, profit, profitRatio

	// return earningsBeforeTax, profit, profitRatio


}