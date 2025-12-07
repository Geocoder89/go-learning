package main

import "github.com/geocoder89/structs/user"

import "fmt"

func main() {
	userFirstName := getUserData("Please enter your first name: ")
	userLastName := getUserData("Please enter your last name: ")
	userBirthdate := getUserData("Please enter your birthdate (MM/DD/YYYY): ")


	var appUser *user.UserDetails

	appUser,err := user.New(userFirstName,userLastName,userBirthdate)

	if err != nil {
		fmt.Println(err)
		return 
	}

	admin, err := user.NewAdmin("test@example.com","user****")

	if err != nil {
		fmt.Println(err)
		return
	}




	// ... do something awesome with that gathered data!

	appUser.OutputUserDetails()
	appUser.ClearUserName()
	appUser.OutputUserDetails()


	admin.UserDetails.OutputUserDetails()
	admin.UserDetails.ClearUserName()
	admin.OutputUserDetails()

}



func getUserData(promptText string) string {
	fmt.Print(promptText)
	var value string
	fmt.Scanln(&value)
	return value
}

