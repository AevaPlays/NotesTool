package actions

import (
	"fmt"
	"notestool/utils"
	"os"
	"time"
)

func AddNote(heading, message, collectionName string) {
	timeStamp := time.Now()
	stamp := timeStamp.Format(time.RFC822)

	if message == "" || len(message) == 0 {
		utils.Clear()
		fmt.Println(utils.Red("It's empty. Not saved"))
		fmt.Println()
		return
	}
	if len(heading) != 0 {
		message = fmt.Sprintf("**%s** %s", heading, message)
	}
	message = stamp + " " + message
	message = utils.Reverse(message)

	fileName := collectionName + ".txt"
	//function that creates note and save it to the existing collection file

	file, err := os.OpenFile(fileName, os.O_APPEND|os.O_WRONLY, 0777)
	if err != nil {
		fmt.Println(utils.Red("Can not read, good bye!"))
	}
	defer file.Close()
	//converting string to byte array to write it to the file
	msg := []byte(message + "\n")
	_, err = file.Write(msg)
	if err != nil {
		fmt.Println(utils.Red("Can not create, good bye!"))
	}

	utils.Clear()
	fmt.Println(utils.Green("Note added succesfully"))
	fmt.Println()

}
