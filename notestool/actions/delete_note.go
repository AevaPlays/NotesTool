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
		utils.NotExist(collectionName)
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
		fmt.Printf(utils.Yellow("You have %v notes. Enter the number of note to remove or 0 to cancel:\n"), amount)
		xxx, err3 := strconv.Atoi(input.Scanner())
		noteNumber = xxx
		if err3 != nil {
			utils.Clear()
			fmt.Println(utils.Red("Not a number. Please try again."))
			continue
		} else if noteNumber > 0 && noteNumber <= amount {
			break
		} else if noteNumber == 0 {
			return true
		} else {
			utils.Clear()
			fmt.Println(utils.Red("Wrong number. Please try again."))
		}
	}

	//rewriting notes without deleted line
	var newLines []string
	for i, line := range lines {
		if i != noteNumber {
			newLines = append(newLines, line)
		}
	}

	if errScan := scanner.Err(); errScan != nil {
		fmt.Println(utils.Red("Error reading file:"), errScan)
	}

	var newData string
	for _, line := range newLines {
		newData += line + "\n"
	}
	var data []byte
	data = append(data, []byte(newData)...)

	errWrite := os.WriteFile(filepath, data, 0777)
	if errWrite != nil {
		fmt.Println(utils.Red("Oops, can't rewrite it. Becouse: "), errWrite)
	}
	utils.Clear()

	if amount == 0 { //to remove emty collection
		fmt.Printf(utils.Green("Collection %v is empty now.\n"), collectionName)
		for {
			fmt.Printf(utils.Yellow("If you want to delete empty collection type")+
				utils.Red(" %v")+
				utils.Yellow(" or enter anything else to exit.\n"), collectionName)
			answer := input.Scanner()
			if answer == collectionName {

				err := os.Remove(filepath)
				if err != nil {
					fmt.Println(err)
				}

				fmt.Printf(utils.Green("Collection %v deleted. Program ends.\nThank you\n"), collectionName)
				return false
			} else {
				return true
			}
		}
	} else if amount > 0 {
		fmt.Printf(utils.Green("Note %0*d deleted succesfully."), 3, noteNumber)
		fmt.Println()

	}
	return true
}
