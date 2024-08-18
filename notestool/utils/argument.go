package utils

import "os"

func Arguments() string {
	if len(os.Args) < 2 {
		return ""
	}
	args := os.Args[1:]
	var collectionName string
	for _, x := range args {
		collectionName += x + "_"
	}
	collectionName = collectionName[:len(collectionName)-1]
	return collectionName
}

// my notes my_notes
