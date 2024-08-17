package menu

import "fmt"

func Menu() {

	//variables with strings and menu logig with inputs
	//Amira

	/*Welcome to the notes tool!

	  Select operation:
	  1. Show notes.
	  2. Add a note.
	  3. Delete a note.
	  4. Exit.
	  1

	  1.
	  Notes:
	  001 - note one
	  002 - note two

	  2.
	  Enter the note text:
	  note three

	  Notes:
	  001 - note one
	  002 - note two
	  003 - note three

	  3.
	  Enter the number of note to remove or 0 to cancel:
	  3

	  Notes:
	  001 - note one
	  002 - note two
	*/

	var sel_operation int

	fmt.Println("Welcome to the notes tool!")

	fmt.Printf("\nSelect operation:\n1. Show notes.\n2. Add a note.\n3. Delete a note.\n4. Exit.")
	fmt.Scan(&sel_operation)

	switch sel_operation {

	case 1:

		fmt.Println("Notes:")

	case 2:

		fmt.Println("Enter the note text:")

	case 3:

		fmt.Println("Enter the number of note to remove or 0 to cancel:")

	default:

		break

	}
}
