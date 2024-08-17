package main

import (
	"fmt"
	addnote "notestool/add_note"
	shownotes "notestool/show_notes"
)

// func printLastNLines(lines []string, num int) []string {
// 	var printLastNLines []string
// 	for i := len(lines) - num; i < len(lines); i++ {
// 		printLastNLines = append(printLastNLines, lines[i])
// 	}
// 	return printLastNLines
// }

func main() {
	collectionName := "myfile"

	shownotes.ShowNotes(collectionName)

	addnote.AddNote("Hello my friends", collectionName)

	fmt.Println()
	shownotes.ShowNotes(collectionName)
	// deletenote.DeleteNote(collectionName, 3)

	var sel_operation int

	fmt.Println("Welcome to the notes tool!")
	
	fmt.Printf("\nSelect operation:\n1. Show notes.\n2. Add a note.\n3. Delete a note.\n4. Exit.")
	fmt.Scan(&sel_operation)

	switch sel_operation{

		case 1:
			//show notes
			fmt.Println("Notes:")
			//call add_note function

		case 2:
			//add notes
			fmt.Println("Enter the note text:")
			//call show_note function

		case 3:
			//delete notes
			fmt.Println("Enter the number of note to remove or 0 to cancel:")
			//call delete_note function

		default:

			//exit
			break

	}
}

// $ ./notestool testtag
// Welcome to the notes tool!

// Select operation:
// 1. Show notes.
// 2. Add a not
// 3. Delete a note.
// 4. Exit.
// 1

// Notes:
// 001 - note one
// 002 - note two

// Select operation:
// 1. Show notes.
// 2. Add a note.
// 3. Delete a note.
// 4. Exit.
// 2

// Enter the note text:
// note three

// Select operation:
// 1. Show notes.
// 2. Add a note.
// 3. Delete a note.
// 4. Exit.
// 1

// Notes:
// 001 - note one
// 002 - note two
// 003 - note three

// Select operation:
// 1. Show notes.
// 2. Add a note.
// 3. Delete a note.
// 4. Exit.
// 3

// Enter the number of note to remove or 0 to cancel:
// 3

// Select operation:
// 1. Show notes.
// 2. Add a note.
// 3. Delete a note.
// 4. Exit.
// 1

// Notes:
// 001 - note one
// 002 - note two

// Select operation:
// 1. Show notes.
// 2. Add a note.
// 3. Delete a note.
// 4. Exit.
// 4
