package addnote

import (
	"fmt"
	"log"
	"os"
)

func AddNote(message, collectionName string) {
	fileName := collectionName + ".txt"
	//function that creates note and save it to the existing collection file
	file, err := os.OpenFile(fileName, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0777)
	if err != nil {
		log.Fatal(err)
	}

	defer file.Close()

	msg := []byte("\n" + message)
	_, err = file.Write(msg)
	if err != nil {
		log.Fatal(err)
	}

	fmt.Println("Note added succesfully")
}
