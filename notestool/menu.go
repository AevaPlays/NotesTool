package main

import (
	"fmt"
	"notestool/actions"
	"notestool/input"
)

func Menu() {

	fmt.Println("Welcome to the notes tool!")

	fmt.Printf("\nSelect operation:\n1. Show notes.\n2. Add a note.\n3. Delete a note.\n4. Exit.")

	sel_operation := input.Scanner()

	switch sel_operation {

	case "1":

		fmt.Println("Notes:")
		actions.ShowNotes("myfile")

	case "2":

		fmt.Println("Enter the note text:")
		//scanner
		//addNote(message, myfile)

	case "3":

		fmt.Println("Enter the number of note to remove or 0 to cancel:")
		//deleteNote()
		// if 0 again continue

	default:

		break

	}
}
