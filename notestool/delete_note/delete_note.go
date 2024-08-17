package deletenote

func DeleteNote(collectionName string, noteNumber int) {
	//deletes note, not the file (or file as well?)

	// errorMessage := fmt.Sprintf("Collection %v does not exist.\n", collectionName)

	// filepath := collectionName + ".txt"

	// file, err := os.Open(filepath)
	// if err != nil {
	// 	fmt.Println(errorMessage)
	// 	return
	// }
	// defer file.Close()

	// var lines []string
	// scanner := bufio.NewScanner(file)
	// for scanner.Scan() {
	// 	lines = append(lines, scanner.Text()) //here we have to find specific line
	// }

	// if err := scanner.Err(); err != nil {
	// 	fmt.Println("Error reading file:", err)
	// }

}

// package main

// import (
//     "fmt"
//     "os"
// )

// func main() {
//     err := os.Remove("data.bin")
//     if err != nil {
//         fmt.Println(err)
//     }
//     fmt.Println("File deleted")
// }





func removeNote() {
    if len(notes) == 0 {
        fmt.Println("No notes to remove.")
        fmt.Println("Press Enter to continue...")
        bufio.NewReader(os.Stdin).ReadBytes('\n')
        return
    }
    showNotes()
    indexStr := getUserInput("Enter the number of the note to remove: ")
    var index int
    fmt.Sscanf(indexStr, "%d", &index)
    if index < 1 || index > len(notes) {
        fmt.Println("Invalid note number.")
    } else {
        notes = append(notes[:index-1], notes[index:]...)
        fmt.Println("Note removed successfully.")
    }
    fmt.Println("Press Enter to continue...")
    bufio.NewReader(os.Stdin).ReadBytes('\n')
}
