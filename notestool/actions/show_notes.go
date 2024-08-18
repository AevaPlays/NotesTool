package actions

import (
	"bufio"
	"fmt"
	"notestool/utils"
	"os"
)

func ShowNotes(collectionName string) {
	utils.Clear()

	filepath := collectionName + ".txt"
	file, err := os.Open(filepath)
	if err != nil {
		NotExist(collectionName)
		return
	}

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
	if len(lines) == 1 {
		fmt.Println("Collection is empty.")
		fmt.Println()
		defer file.Close()
		return
	}
	fmt.Println("Notes:")
	fmt.Println()

	for i, line := range lines[1:] {
		number := fmt.Sprintf("%0*d - ", 3, i+1)
		fmt.Println(number + utils.Reverse(line))
		if i == len(lines)-1 {
			fmt.Println()
		}
	}
	fmt.Println()
	defer file.Close()
}

//function that shows notes saved in file
