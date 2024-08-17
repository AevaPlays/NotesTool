package actions

import (
	"fmt"
	"notestool/utils"
	"os"
)

func AddNote(message, collectionName string) {
	message = utils.Reverse(message)

	fileName := collectionName + ".txt"
	//function that creates note and save it to the existing collection file
	file, err := os.OpenFile(fileName, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0777)
	if err != nil {
		fmt.Println("Can not read, good bye!")
	}

	defer file.Close()

	// need to add filter for first note
	msg := []byte(message + "\n")
	_, err = file.Write(msg)
	if err != nil {
		fmt.Println("Can not create, good bye!")
	}
	utils.Clear()
	fmt.Println("\nNote added succesfully")
	fmt.Println()

}
