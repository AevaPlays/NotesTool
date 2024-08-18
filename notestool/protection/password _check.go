package protection

import (
	"bufio"
	"fmt"
	"notestool/input"
	"notestool/utils"
	"os"
)

func PasCheck(collectionName string) bool {
	access := false
	fmt.Printf("Please enter password for %v:\n", collectionName)
	password := input.Scanner()
	password = collectionName + password

	filepath := collectionName + ".txt"
	file, err := os.Open(filepath)
	if err != nil {
		//
		fmt.Println("Can't open.")
	}
	defer file.Close()

	var lines []string
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		lines = append(lines, scanner.Text())

	}

	if err := scanner.Err(); err != nil {
		fmt.Println("Error reading file:", err)
	}

	if len(lines) == 0 {
		utils.Clear()
		fmt.Println("Error. Cant find the key!")
		fmt.Println()
		return false
	}

	if password == Decrypt_rot13(lines[0]) {
		// fmt.Println(lines)
		return true
	}

	return access
}
