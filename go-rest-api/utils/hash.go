package utils

import "golang.org/x/crypto/bcrypt"


func HashPassword(password string) (string, error) {
	hash, err := bcrypt.GenerateFromPassword([]byte(password),14)
	return string(hash), err

}
func CheckPassword(enteredPassword, dbPassword string) bool {
	err := bcrypt.CompareHashAndPassword([]byte(dbPassword),[]byte(enteredPassword))
	
	return err == nil
}