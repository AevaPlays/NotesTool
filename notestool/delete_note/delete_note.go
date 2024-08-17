package deletenote

func DeleteNote(collectionName string, noteNumber int) {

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

