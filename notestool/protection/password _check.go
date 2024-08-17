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

	filepath := "../protection/key.txt"
	file, err := os.Open(filepath)
	if err != nil {
		//
		return false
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

	for _, line := range lines {
		if password == Decrypt_rot13(line) {
			access = true
		}

	}
	return access

}
