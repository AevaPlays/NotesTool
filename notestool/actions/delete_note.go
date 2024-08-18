package actions

import (
	"bufio"
	"fmt"
	"notestool/input"
	"notestool/utils"
	"os"
	"strconv"
)

func DeleteNote(collectionName string) bool {
	//Reading lines
	noteNumber := -1
	filepath := collectionName + ".txt"
	file, errOpen := os.Open(filepath)
	if errOpen != nil {
		NotExist(collectionName)
		return false
	}
	defer file.Close()

	var lines []string
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		lines = append(lines, scanner.Text())
	}
	amount := len(lines) - 1
	//handling input
	for amount > 0 {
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
			return true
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

	if amount == 0 { //to remove emty collection
		fmt.Printf("Collection %v is empty now.\n", collectionName)
		for {
			fmt.Printf("If you want to delete empty collection type %v or enter anything else.\n", collectionName)
			answer := input.Scanner()
			if answer == collectionName {
				err := os.Remove(filepath)
				if err != nil {
					fmt.Println(err)
				}
				fmt.Printf("Collection %v deleted. Program ends.\nThank you\n", collectionName)
				return false
			} else {
				return true
			}
		}
	} else {
		fmt.Printf("Note %0*d deleted succesfully. You have %v notes left.\n", 3, noteNumber, amount)
		fmt.Println()

	}
	return true
}
