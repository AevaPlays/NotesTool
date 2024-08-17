package deletenote

import (
	"bufio"
	"fmt"
	"log"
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

	data := []byte(lines)
	err := os.WriteFile(filepath, data, 0777)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("file written successfully.")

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
