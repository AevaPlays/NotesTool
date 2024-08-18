package main

import (
	"fmt"
	"notestool/actions"
	"notestool/input"
	"notestool/protection"
	"notestool/utils"
	"os"
)

func main() {

	args := os.Args[1:]
	var collectionName string
	for _, x := range args {
		collectionName += x + "_"
	}
	collectionName = collectionName[:len(collectionName)-1]
	if utils.FileCheck(collectionName) {
		protection.PasCheck(collectionName)
	} else {
		protection.PasSetUp(collectionName)
	}

	utils.Clear()
	fmt.Println("Welcome to the notes tool!")
	fmt.Println()
	for {
		fmt.Printf("Select operation:\n1. Show notes.\n2. Add a note.\n3. Delete a note.\n4. Exit.\n")

		sel_operation := input.Scanner()

		switch sel_operation {

		case "1":

			fmt.Println("Notes:")
			actions.ShowNotes(collectionName)

		case "2":
			utils.Clear()
			fmt.Println("Enter the note text:")
			message := input.Scanner()
			actions.AddNote(message, collectionName)

		case "3":
			var noteNumber int
			utils.Clear()
			fmt.Println("Enter the number of note to remove or 0 to cancel:")
			fmt.Sscanf(input.Scanner(), "%d", &noteNumber) //add wrong input handler
			actions.DeleteNote(collectionName, noteNumber)

		case "4":

			return

		default:
			utils.Clear()
			fmt.Print("\nWrong choise. try again!\n")
			fmt.Println()
		}

	}
}
