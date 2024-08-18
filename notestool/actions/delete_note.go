package actions

import (
	"bufio"
	"fmt"
	"notestool/input"
	"notestool/utils"
	"os"
	"strconv"
)

func DeleteNote(collectionName string) {
	//Reading lines
	var noteNumber int
	filepath := collectionName + ".txt"
	file, errOpen := os.Open(filepath)
	if errOpen != nil {
		NotExist(collectionName)
		return
	}
	defer file.Close()

	var lines []string
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		lines = append(lines, scanner.Text())
	}
	amount := len(lines) - 1
	//handling input
	for {
		fmt.Printf("You have %v notes. Enter the number of note to remove or 0 to cancel:\n", amount)
		xxx, err3 := strconv.Atoi(input.Scanner())
		noteNumber = xxx
		if err3 != nil {
			utils.Clear()
			fmt.Println("Not a number. Please try again.")
			continue
		} else if noteNumber > 0 && noteNumber <= amount {
			break
		} else if noteNumber == 0 {
			return
		} else {
			utils.Clear()
			fmt.Println("Wrong number. Please try again.")
		}
	}

	//rewriting notes without deleted line
	var newLines []string
	for i, number := range lines {
		if i != noteNumber {
			newLines = append(newLines, number)
		}
	}

	if errScan := scanner.Err(); errScan != nil {
		fmt.Println("Error reading file:", errScan)
	}

	var newData string
	for _, line := range newLines {
		newData += line + "\n"
	}
	var data []byte
	data = append(data, []byte(newData)...)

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
		fmt.Printf("Note %0*d deleted succesfully. You have %v notes left.\n", 3, noteNumber, amount-2)
		fmt.Println()
	}

}
