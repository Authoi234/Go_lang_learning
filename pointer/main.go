package main

import "fmt"

func multiplyValueByReference(num *int, multiplier int) {
	*num = multiplier * *num
}

func main() {
	// var num int
	// num = 20
	num := 20
	
	// var ptr *int
	// ptr = &num
	ptr := &num

	fmt.Println("Num has value : ", num)
	fmt.Println("Address of num :", ptr)

	var pointer *string // Default pointer nil
	if pointer == nil {
		fmt.Println("Pointer is not assigned")
	}

	multiplyValueByReference(&num, 234)

	fmt.Println("New value of num:", num)


}