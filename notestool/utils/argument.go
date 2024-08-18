package utils

import "os"

func Arguments() string {
	args := os.Args[1:]
	var collectionName string
	for _, x := range args {
		collectionName += x + "_"
	}
	collectionName = collectionName[:len(collectionName)-1]
	return collectionName
}
