package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

func main() {
	// fmt.Println("Hey, Whats your name?")
	
	// Scan function
	// var name string;
	// fmt.Scan(&name)  // Read input till space
	// fmt.Println("Hello sir,",name)
	
	// Bufio Reader
	
	reader := bufio.NewReader(os.Stdin)
	// name, _ := reader.ReadString('\n')
	// fmt.Println("Hello sir,", name)
	
	fmt.Println("Hey, Whats your name and age?")
	input, _ := reader.ReadString('\n')
	fields := strings.Fields(input)
	name := strings.Join(fields[:len(fields)-1], " ")
	age, _ := strconv.Atoi(fields[len(fields)-1])
	fmt.Println(fields)
	fmt.Printf("Your name is %s and age is %d\n", name,age)

}