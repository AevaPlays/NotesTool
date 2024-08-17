package actions

import (
	"bufio"
	"fmt"
	"log"
	"os"
)

func DeleteNote(collectionName string, noteNumber int) {

	errorMessage := fmt.Sprintf("Collection %v does not exist.\n", collectionName)

	filepath := collectionName + ".txt"
	file, err := os.Open(filepath)
	if err != nil {
		fmt.Println(errorMessage)
		return
	}
	defer file.Close()

	var lines []string
	lineNumber := 1
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		if lineNumber != noteNumber {
			lines = append(lines, scanner.Text())
		}
		lineNumber++
	}
	if err := scanner.Err(); err != nil {
		fmt.Println("Error reading file:", err)
	}

	var doc string
	for _, line := range lines {
		doc += line + "\n"
	}
	var data []byte
	data = append(data, []byte(doc)...)

	errWrite := os.WriteFile(filepath, data, 0777)
	if errWrite != nil {
		log.Fatal(err)
	}
	fmt.Printf("Note %0*d deleted succesfully.\n", 3, noteNumber)
}
