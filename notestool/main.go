package main

import (
	"fmt"
	addnote "notestool/add_note"
	shownotes "notestool/show_notes"
	"os"
)

func main() {
	
	fmt.Println("Welcome to the notes tool!")
	fmt.Printf("\nSelect operation:\n1. Show notes.\n2. Add a note.\n3. Delete a note.\n4. Exit.")
	sel_operation := Scanner()

	switch sel_operation {

	case "1":

		fmt.Println("Notes:")
		shownote.ShowNotes("myfile")
		fmt.Print("\033[H\033[2J")

	case "2":

		fmt.Println("Enter the note text:")
		//scanner
		//addNote(message, myfile)
		//fmt.Print("\033[H\033[2J")

	case "3":

		fmt.Println("Enter the number of note to remove or 0 to cancel:")
		//deleteNote()
		// if 0 again continue
		//fmt.Print("\033[H\033[2J")

	case "4":
		break

	case "help":
		ftm.Println("Navigate the menu using numbers to view, add, or delete notes. Press 4 to exit.")
		fmt.Print("\033[H\033[2J")

	default:
		//error message
		fmt.Println("Error: Invalid input.")
		fmt.Print("\033[H\033[2J")
		
	}
}
