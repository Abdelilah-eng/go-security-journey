package main

import (
	"errors"
	"fmt"
	"os"

	"golang.org/x/crypto/bcrypt"
)

func hashPassword(password string) (string, error) {

	if len(password) == 0 {
		return "", errors.New("empty password")
	}
	
	if len(password) > 72 {
	    return "", errors.New("password is long (max 72 bytes)")
	}

	     hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return "", err
	 }

	return string(hash), nil
}

func verifyPassword(password string, hash string) (bool, error) {

	if len(password) == 0 || len(hash) == 0 {
		return false, errors.New("invalid input")
	}

	   err := bcrypt.CompareHashAndPassword([]byte(hash), []byte(password))
	if err != nil {
		return false, nil
	   }
	   
	return true, nil
 }

func main() {

	password := "81gwuqiabq"

	hash, err := hashPassword(string(password))
	if err != nil {
		fmt.Println("Error:", err)
		return
	 }

	err = os.WriteFile("pass.txt", []byte(hash), 0600)
	if err != nil {
		fmt.Println("Error:", err)
		return
	  }

	stored, err := os.ReadFile("pass.txt")
	if err != nil {
		fmt.Println("Error:", err)
		return
 }

	ok, err := verifyPassword(string(password), string(stored))
	if err != nil {
		fmt.Println("Error:", err)
		return
	}

	fmt.Println("Login success", ok)
} 
