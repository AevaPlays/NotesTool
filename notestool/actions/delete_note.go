package actions

import (
	"bufio"
	"fmt"
	"notestool/utils"
	"os"
)

func DeleteNote(collectionName string, noteNumber int) {
	if noteNumber == 0 {
		return
	}

	filepath := collectionName + ".txt"
	file, errOpen := os.Open(filepath)
	if errOpen != nil {
		NotExist(collectionName)
		return
	}
	defer file.Close()

	var lines []string
	lineNumber := 0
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

	if len(data) == 1 { //to remove emty collection
		fmt.Printf("Collection %v is empty now.\n", collectionName)
		//press 0 to delete it
		fmt.Println()
	} else {
		fmt.Printf("Note %0*d deleted succesfully.\n", 3, noteNumber)
		fmt.Println()
	}

}
