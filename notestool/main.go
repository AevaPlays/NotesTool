package main

import (
	"fmt"
	"notestool/actions"
	"notestool/input"
	"notestool/protection"
	"notestool/utils"
)

func main() {
	welcomeMessage := utils.Green("Welcome to the notes tool!")
	mainMenu := utils.Green("Select operation:\n") + utils.Yellow("1. Show notes.\n2. Add a note.\n3. Delete a note.\n") +
		utils.Red("4. Exit.\n")
	enterText := utils.Green("Enter the note text:")
	enterHeading := utils.Green("Enter heading of your note:")
	invalidInput := utils.Red("\nWrong choise. try again!\n")
	wrongFile := utils.Red("This is not a collection. Do not trick me\n")

	collectionName := utils.Arguments()

	if collectionName == "" {
		fmt.Println(utils.Red("Collection name is not recognized"))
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
		count = 1
		fmt.Println(mainMenu)

		sel_operation := input.Scanner()

		switch sel_operation {

		case "1":
			actions.ShowNotes(collectionName)

		case "2":
			utils.Clear()
			fmt.Println(enterHeading)
			heading := input.Scanner()
			fmt.Println(enterText)
			message := input.Scanner()
			actions.AddNote(heading, message, collectionName)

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
		return

	}
}
