package utils

import "os"

func FileCheck(collectionName string) bool {
	var exists bool
	fileCheck, err1 := os.OpenFile(collectionName+".txt", os.O_RDONLY, 0777)
	if os.IsNotExist(err1) {
		exists = false
	} else {
		exists = true
	}
	defer fileCheck.Close()
	return exists
}
