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
	def := "0000"

	filepath := collectionName + ".txt"

	file, err := os.Open(filepath)
	if err != nil {
		fmt.Println("Can't open.")
	}
	defer file.Close()

	var lines []string
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		lines = append(lines, scanner.Text())
	}

	if len(lines) == 0 {
		utils.Clear()
		fmt.Println("Error. Cant find the key!")
		fmt.Println()
		return false
	}

	if collectionName+def == Decrypt_rot13(lines[0]) {
		return true
	}

	if err := scanner.Err(); err != nil {
		fmt.Println("Error reading file:", err)
	}

	fmt.Printf("Please enter password for %v:\n", collectionName)
	password := input.Scanner()
	password = collectionName + password

	if password == Decrypt_rot13(lines[0]) {
		return true
	}

	return access
}
