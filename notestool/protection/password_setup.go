package protection

import (
	"fmt"
	"notestool/input"
	"notestool/utils"
	"os"
)

func PasSetUp(collectionName string) {
	utils.Clear()
	password := "xxxx"
	//check and create
	for {
		fmt.Printf("You are creating new collection %v\nPlease create a password for it.\nIf you do not want use password type 0000.\n", collectionName)

		password = input.Scanner() //add filter for it
		utils.Clear()
		if password == "0000" {
			break
		} else {
			fmt.Print("\nPlease repeat the password:\n")
			password2 := input.Scanner()

			if password == password2 {
				break
			} else {
				utils.Clear()
				fmt.Println("\n Passwords do not match. Please try again or exit.(Ctrl + C)")
			}
		}
	}

	fileName := collectionName + ".txt" //for test

	file, err := os.OpenFile(fileName, os.O_CREATE|os.O_WRONLY, 0777)
	if err != nil {
		fmt.Println("Can not read, good bye!")
	}

	defer file.Close()

	key := Encrypt_rot13(collectionName + password)
	msg := []byte(key + "\n")

	_, err = file.Write(msg)
	if err != nil {
		fmt.Println("Can not create, good bye!")
	}
	utils.Clear()
	fmt.Println("\nPassword created.")
	fmt.Println()

}
