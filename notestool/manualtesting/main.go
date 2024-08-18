package main

import "notestool/protection"

func main() {
	protection.PasSetUp("pop")
	b := protection.PasCheck("pop")
	println(b)
	// file, err := os.OpenFile("pop.txt", os.O_RDONLY, 0777)
	// if os.IsNotExist(err) {
	// 	fmt.Println(false)
	// } else {
	// 	fmt.Println(true)
	// }
	// defer file.Close()
}
