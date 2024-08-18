package protection

import (
	"fmt"
	"notestool/utils"
)

func Password(collectionName string) bool {
	acess := false
	if utils.FileCheck(collectionName) {
		for {
			acess = PasCheck(collectionName)
			if acess {
				break
			} else {
				utils.Clear()
				fmt.Println("\nWrong password!!")
				fmt.Println()
			}
		}
	} else {
		PasSetUp(collectionName)
		acess = true
	}
	return acess
}
