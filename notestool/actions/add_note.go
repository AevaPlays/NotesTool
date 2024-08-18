package actions

import (
	"fmt"
	"notestool/utils"
	"os"
	"time"
)

func AddNote(message, collectionName string) {
	timeStamp := time.Now()
	stamp := timeStamp.Format(time.RFC822)

	if message == "" || len(message) == 0 {
		utils.Clear()
		fmt.Println("It's empty. Not saved")
		return
	}
	message = stamp + " " + message
	message = utils.Reverse(message)

	fileName := collectionName + ".txt"
	//function that creates note and save it to the existing collection file
	file, err := os.OpenFile(fileName, os.O_APPEND|os.O_WRONLY, 0777)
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
	fmt.Println("Note added succesfully")
	fmt.Println()

}
