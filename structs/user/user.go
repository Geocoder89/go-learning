package user

import (
	"fmt"
	"time"
	"errors"
)
type UserDetails struct  {
	firstName string
	lastName string
	birthdate string
	createdAt time.Time
}

type Admin struct {
	email string
	password string
	UserDetails
}

func (u *UserDetails) OutputUserDetails () {
	fmt.Println(u.firstName, u.lastName,u.birthdate,u.createdAt)
}

func (u *UserDetails) ClearUserName() {
	u.firstName = ""
	u.lastName = ""
}

// constructor: utility function used to create a struct 
func New(firstName, lastName, birthDate string) (*UserDetails, error){


	if firstName == "" || lastName == "" || birthDate == "" {
		return nil, errors.New("First name, last name and birthdate are required")
	}
	return &UserDetails{
		firstName: firstName,
		lastName: lastName,
		birthdate: birthDate ,
		createdAt: time.Now(),
	}, nil
}

func NewAdmin(email, password string) (*Admin,error) {
		if email == "" || password == ""  {
		return nil, errors.New("Email and Password are required")
	}
	return &Admin {
		email: email,
		password: password,
		UserDetails: UserDetails{
			firstName: "ADMIN",
			lastName: "ADMIN",
			birthdate: "----",
			createdAt: time.Now(),
		},
	},nil
}