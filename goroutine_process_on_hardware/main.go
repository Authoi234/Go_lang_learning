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

***But thats not directly happen, the main story:***

binary of all constants and all functions are in Code segment
Data segment is like the global memory containing all global variables

"Go" will process that will load the "Go Runtime"

"Go Runtime" is a Virtual OS , a mini OS. 

It will go in stack and stack runs its programs one by one

Thread runs a functions from Stack;
By kernel's decision and order, CPU runs Thread to run functions from stack.
Kernel is run by OS
OS is run by CPU
kernel orders cpu to run which thread when.

So, go runtime will take 8 mb and start to run

go runtime initializes:
	i. Go routine scheduler 
	ii. Heap allocator
	iii. Garbage Collector
	iv. Logical processors

Now, think that our CPU has 2 cores and 4 Virtual processors
Then, Go runtime will create 4 logical processors, that doesnt really exists but logically exists
they will make os 4 threads, they will make 8mb stacks
these 4 threads are supporting thread, and stacks are supporting stacks

now kernel can execute 4 + 1(main thread) = 5 threads

Logical processors handles the os threads
Now the scheduler will decide which task will be given to whom

Now as the developer creates goroutine, they will run in logical processors
If load of goroutine is very much , then go runtime will create another virtual processor
That processor will create a new OS thread , allocating 8 mb in RAM

A goroutine allocates 2KB of stack

If ram has no space left but load increases, by context switching again and again, each go routine will take so much time that it looks that the computer is hang

but first the mini OS - go runtime will create a single go routine the routine for main function

Main go routine take an stack of 2KB in heap 
There the main stackframe will be created
and code runs here

For the printHello function in goroutine, it will create another stack in heap which will create printHello stackframe . that is new goroutine
But if normal code runs, it will create another stackframe in the main stack in heap
each stackframe in stack in heap will use data segment and code segment 
If the space of 2KB finishes, then go runtime will copy everything here then it will take another stack of more space then will paste the copied things
Then it will delete the old routine with the small stack

when all routines codes run they run the functions, other routines
at the same time , your code wont sit and wait , main function code goes on, after it completes, to give the left routines time to end we give time.sleep for a while

*/