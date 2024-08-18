package main

import (
	"fmt"
	"notestool/actions"
	"notestool/input"
	"notestool/protection"
	"notestool/utils"
)

func main() {
	collectionName := utils.Arguments()

	acess, emptyLine := protection.Password(collectionName)

	utils.Clear()

	fmt.Println("Welcome to the notes tool!")
	fmt.Println()
	for acess && !emptyLine {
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
			// var noteNumber int
			utils.Clear()
			if !actions.DeleteNote(collectionName) {
				return
			}

		case "4":

			return

		default:
			utils.Clear()
			fmt.Print("\nWrong choise. try again!\n")
			fmt.Println()
		}

	}
	if emptyLine {
		fmt.Println("This is not a collection. this is smth else.")
	}
}
