package main

import "notestool/actions"

func main() {

	collectionName := "myfile"

	actions.AddNote("Delete func works", collectionName)

	actions.ShowNotes(collectionName)

	actions.DeleteNote(collectionName, 6)

	actions.ShowNotes(collectionName)

	// var sel_operation int

	// fmt.Println("Welcome to the notes tool!")

	// fmt.Printf("\nSelect operation:\n1. Show notes.\n2. Add a note.\n3. Delete a note.\n4. Exit.")
	// fmt.Scan(&sel_operation)

	// switch sel_operation {

	// case 1:
	// 	//show notes
	// 	fmt.Println("Notes:")
	// 	//call add_note function

	// case 2:
	// 	//add notes
	// 	fmt.Println("Enter the note text:")
	// 	//call show_note function

	// case 3:
	// 	//delete notes
	// 	fmt.Println("Enter the number of note to remove or 0 to cancel:")
	// 	//call delete_note function

	// default:

	// 	//exit
	// 	break
	// }
}
