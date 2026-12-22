package main

import "fmt"

func main() {
	var name string = "Authoi" // Overhead = 16 bytes + 6 bytes(ascii character is 1 byte) = 22 bytes
	fmt.Println(len(name)) // 6

	type stringStruct struct { //total 16 bytes
		data *byte // 8 bytes
		len int // 8 bytes
	}
}