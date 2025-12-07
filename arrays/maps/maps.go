package maps

import "fmt"


func main() {
	websites := map[string]string {
		"google": "www.google.com",
		"microsoft": "www.microsoft.com",
	}

	fmt.Println(websites)

	fmt.Println(websites["google"])

	websites["linkedIn"] = "https://linkedin.com"

	fmt.Println(websites)

	delete(websites,"linkedIn")

	fmt.Println(websites)

	// with maps, any value can be a key, even a struct
	// 
}