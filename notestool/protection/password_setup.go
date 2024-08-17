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
	// collName := collectionName + ".txt"

	// collFile, err1 := os.OpenFile(collName, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0777)
	// if err1 != nil {
	// 	fmt.Println("Can not read, good bye!")
	// }

	// defer collFile.Close()

	for {
		fmt.Printf("You are creating new collection %v\nPlease create a password for it:\n", collectionName)

		password = input.Scanner() //add filter for it
		fmt.Print("\n Please repeat the password:\n")
		password2 := input.Scanner()

		if password == password2 {
			break
		} else {
			utils.Clear()
			fmt.Println("\n Passwords do not match. Please try again or exit.(Ctrl + C)")
		}
	}

	fileName := "../protection/key.txt" //for test

	file, err := os.OpenFile(fileName, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0777)
	if err != nil {
		fmt.Println("Can not read, good bye!")
	}

	defer file.Close()

	password = Encrypt_rot13(password)
	msg := []byte(password + "\n")

	_, err = file.Write(msg)
	if err != nil {
		fmt.Println("Can not create, good bye!")
	}
	utils.Clear()
	fmt.Println("\nPassword created.")
	fmt.Println()

}
