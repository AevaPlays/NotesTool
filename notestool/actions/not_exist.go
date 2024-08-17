package actions

import "fmt"

func NotExist(collectionName string) {
	errorMessage := fmt.Sprintf("Collection %v does not exist.\nAdd a note to create.\n", collectionName)
	fmt.Println(errorMessage)
}
