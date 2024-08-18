package protection

import (
	"fmt"
	"notestool/utils"
)

func Password(collectionName string) (bool, bool) {
	acess := false
	emptyLine := false

	if utils.FileCheck(collectionName) {
		for {
			acess, emptyLine = PasCheck(collectionName)
			if acess {
				break
			} else if emptyLine {
				return false, true
			} else {
				utils.Clear()
				fmt.Println(utils.Red("\nWrong password!!"))
				fmt.Println()
			}
		}
	} else {
		PasSetUp(collectionName)
		acess, emptyLine = true, false
	}
	return acess, emptyLine
}
