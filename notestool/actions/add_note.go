package actions

import (
	"fmt"
	"os"
)

func AddNote(message, collectionName string) {
	fileName := collectionName + ".txt"
	//function that creates note and save it to the existing collection file
	file, err := os.OpenFile(fileName, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0777)
	if err != nil {
		fmt.Println("Can not read, good bye!")
	}

	defer file.Close()

	msg := []byte("\n" + message)
	_, err = file.Write(msg)
	if err != nil {
		fmt.Println("Can not create, good bye!")
	}

	fmt.Println("Note added succesfully")
}
