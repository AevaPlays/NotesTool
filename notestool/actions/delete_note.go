package actions

import (
	"bufio"
	"fmt"
	"notestool/utils"
	"os"
)

func DeleteNote(collectionName string, noteNumber int) {

	// errorMessage := fmt.Sprintf("Collection %v does not exist.\nAdd a note to create.\n", collectionName)

	filepath := collectionName + ".txt"
	file, errOpen := os.Open(filepath)
	if errOpen != nil {
		NotExist(collectionName)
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
	if errScan := scanner.Err(); errScan != nil {
		fmt.Println("Error reading file:", errScan)
	}

	var newLines string
	for _, line := range lines {
		newLines += line + "\n"
	}
	var data []byte
	data = append(data, []byte(newLines)...)

	errWrite := os.WriteFile(filepath, data, 0777)
	if errWrite != nil {
		fmt.Println("Oops, can't rewrite it. Becouse: ", errWrite)
	}
	utils.Clear()
	fmt.Printf("Note %0*d deleted succesfully.\n", 3, noteNumber)
	fmt.Println()
	if len(data) == 0 { //to remove emty collection
		fmt.Printf("It was the last note. Collection %v is empty.\n", collectionName)
	}

}
