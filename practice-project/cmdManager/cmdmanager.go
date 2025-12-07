package cmdmanager

import "fmt"


type CMDManager struct {

}


func(cmd CMDManager) Readlines ()([]string, error) {
	fmt.Println("Please enter your prices, confirm every price with ENTER")
	var prices []string
	for {
		var price string
		fmt.Print("Price: ")

		fmt.Scan(&price)

		if price == "0" {
			break
		}
		prices = append(prices, price)
	}

	return prices,nil
}




func (fm CMDManager) WriteResult(data any ) error {
	fmt.Println(data)
	return nil
}
