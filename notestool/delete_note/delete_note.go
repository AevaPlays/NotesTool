package deletenote

import (
	"bufio"
	"fmt"
	"os"
)

func DeleteNote(collectionName string, noteNumber int) {
	// deletes note, not the file (or file as well?)

	errorMessage := fmt.Sprintf("Collection %v does not exist.\n", collectionName)

	filepath := collectionName + ".txt"

	file, err := os.Open(filepath)
	if err != nil {
		fmt.Println(errorMessage)
		return
	}
	defer file.Close()

	var lines []string
	scanner := bufio.NewScanner(file)

	lineCount := 1
	for scanner.Scan() {
		if lineCount != noteNumber {
			lines = append(lines, scanner.Text())
		}
		lineCount++
	}

	if err := scanner.Err(); err != nil {
		fmt.Println("Error reading file:", err)
	}

	// file, err := os.Create(filepath)
	// if err != nil {
	// 	return err
	// }
	defer file.Close()

	w := bufio.NewWriter(file)
	for _, line := range lines {
		fmt.Fprintln(w, line)
	}
	// return w.Flush()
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
