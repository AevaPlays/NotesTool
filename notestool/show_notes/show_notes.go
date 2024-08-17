package shownote

import (
	"bufio"
	"fmt"
	"os"
)

func ShowNotes(collectionName string) {

	//probably we do not need that message
	errorMessage := fmt.Sprintf("Collection %v does not exist.\n", collectionName)

	filepath := collectionName + ".txt"
	file, err := os.Open(filepath)
	if err != nil {
		fmt.Println(errorMessage)
		return
	}
	defer file.Close()

	var lines []string
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		lines = append(lines, scanner.Text())

	}
	if err := scanner.Err(); err != nil {
		fmt.Println("Error reading file:", err)
	}

	// print the last 3 lines of the file
	// printLastNLines := printLastNLines(lines, 5)
	for i, line := range lines {
		number := fmt.Sprintf("%0*d - ", 3, i+1)
		fmt.Println(number + line)
		if i == len(lines)-1 {
			fmt.Println()
		}
	}
}

//function that shows notes saved in file
