package main

import (
	"fmt"
	"time"
)

var a = 10

const p = 11

func printHello(num int) {
	fmt.Println("Hello Authoi", num)
}

func main() {
	go printHello(1)
	go printHello(2)
	go printHello(3)
	go printHello(4)
	go printHello(5)

	fmt.Println(a, " ", p)

	time.Sleep(5 * time.Second)
}

/*
	2 phases:
		1. Compilation Phase (compile time)
		2. Execution Phase (run time)

	**********Compile phase*************

	**Code segment*

	p = 11
	printHello = printHello(num int){...}
	main = main(){...}


	go run main.go => compile it => main => ./main (binary file)
	go build main.go => compile it => main (binary file)
*/

// !$**%**%**%**%**%**%**%**%**%**%**%**%**%**%**%**%**$!
/*

As computer starts the OS loads in RAM from the hard disk
The CPU runs the OS.

the space for main binary file is allocacted in hard disk
the main.exe is stored in harddisk

OS will load binary in ram as I run that file
It will take 4 sections the the allocated area in ram
                                                      |-[Garbage Collector of ram]-|
------------------------------------------------------------------
    | Code Segment | Data Segment | Stack | Heap|
------------------------------------------------------------------  ... RAM
	|___________________________________________|
			The memory for the process
			
Heap is dynamic in size.


But thats not directly happen, the main story:

binary of all constants and all functions are in Code segment

"Go" will process that will load the "Go Runtime"

"Go Runtime" is a Virtual OS , a mini OS.

It will go in stack and stack runs its programs one by one

Thread runs a functions from Stack;
By kernel's decision and order, CPU runs Thread to run functions from stack

So, go runtime will run

go runtime initializes:
	i. Go routine scheduler 
	ii. Heap allocator
	iii. Garbage Collector
	iv. Logical processors

*/