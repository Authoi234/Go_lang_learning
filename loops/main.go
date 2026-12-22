package main

import (
	"fmt"
	"strings"
)

func main() {
	// for loops
	for i := 0; i < 10; i++ {
		fmt.Println(i)
	}

	// patteren making
	for i := 1; i < 10; i+=2 {
		fmt.Println(strings.Repeat(" ", (10-i)/2),strings.Repeat("*", i))
	}

	// while like loop
	total := 1
	for total < 1000 {
		fmt.Printf("multiplying by 2 .")
		total *= 2
		fmt.Println("Total is : ", total)
	}

	// Infinite loop
	sum := 0
	for {
		sum += 1
		if sum == 10 {
			break
		}
	}
	fmt.Println("sum is:",sum, "by infinite loop")
	
	// Do-while like loop
	// for {
	// 	// doWork()

	// 	if !keepGoing {
	// 		break
	// 	}
	// }

	// Iterating
	numbers := []int{1,2,3,4,5}

	for index, value := range numbers {
		fmt.Printf("Index is %d , and value is %d\n", index, value)
	}

	// Loop in strings
	data := "Alhamdulillah"

	for index, char := range data {
		fmt.Printf("Index is %d , and character is %c\n", index, char)
	}
}