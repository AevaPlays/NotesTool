package main

import (
	"fmt"
	"notestool/actions"
	"notestool/input"
	"notestool/protection"
	"notestool/utils"
)

func main() {
	welcomeMessage := "Welcome to the notes tool!"
	mainMenu := "Select operation:\n1. Show notes.\n2. Add a note.\n3. Delete a note.\n4. Exit.\n"
	enterText := "Enter the note text:"
	invalidInput := "\nWrong choise. try again!\n"
	wrongFile := "This is not a collection. Do not trick me\n"

	collectionName := utils.Arguments()
	if collectionName == "" {
		fmt.Println("Collection name is not recognized")
		return
	}

	acess, emptyLine := protection.Password(collectionName)
	count := 0
	utils.Clear()
	for acess && !emptyLine {

		if count == 0 {
			fmt.Println(welcomeMessage)
			fmt.Println()
		}
		count++
		fmt.Println(mainMenu)

		sel_operation := input.Scanner()

		switch sel_operation {

		case "1":
			actions.ShowNotes(collectionName)

		case "2":
			utils.Clear()
			fmt.Println(enterText)
			message := input.Scanner()
			actions.AddNote(message, collectionName)

		case "3":
			utils.Clear()
			if !actions.DeleteNote(collectionName) {
				return
			}

		case "4":

			return

		default:
			utils.Clear()
			fmt.Print(invalidInput)
			fmt.Println()
		}

	}
	if emptyLine {
		fmt.Println(wrongFile)
	}
}
