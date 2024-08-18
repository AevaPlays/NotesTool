package protection

import (
	"bufio"
	"fmt"
	"notestool/input"
	"notestool/utils"
	"os"
)

func PasCheck(collectionName string) (bool, bool) {
	// acess, emptyLine
	def := "0000"

	filepath := collectionName + ".txt"

	file, err := os.Open(filepath)
	if err != nil {
		fmt.Println(utils.Red("Can't open."))
	}
	defer file.Close()

	var lines []string
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		lines = append(lines, scanner.Text())
	}
	//can't handle random files
	var key string
	firstLine := lines[0]
	if len(firstLine) > len(collectionName) {
		key = firstLine[:len(collectionName)]
	}
	if len(lines) == 0 || key != Encrypt_rot13(collectionName) {
		utils.Clear()
		fmt.Println("Key not found.")
		fmt.Println()
		return false, true
	}

	if collectionName+def == Decrypt_rot13(lines[0]) {
		return true, false
	}

	if err := scanner.Err(); err != nil {
		fmt.Println("Error reading file:", err)
	}

	fmt.Printf(utils.Green("Please enter password for %v:\n"), collectionName)
	password := input.Scanner()
	password = collectionName + password

	if password == Decrypt_rot13(lines[0]) {
		return true, false
	}

	return false, false
}
