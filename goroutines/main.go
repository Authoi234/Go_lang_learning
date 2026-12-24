package main

import (
	"fmt"
	"sync"
	"time"
)

func sayHello() {
	fmt.Println("Hello, assalamu alaikum.")
	time.Sleep(2000 * time.Millisecond)

}

func sayHi() {
	// fmt.Println("Hi Authoi")

	fmt.Println("Hi Authoi")
	time.Sleep(1000 * time.Millisecond)
	fmt.Println("Hi ended")
}

var worker func(int) = func (id int) {
	time.Sleep(300 * time.Millisecond)
	fmt.Printf("worker %d done\n", id)
}

func main() {
	// go sayHello()
	// sayHi()

	// time.Sleep(1000 * time.Millisecond)
	go sayHello()
	go sayHi()

	time.Sleep(1000 * time.Millisecond)

	var wg sync.WaitGroup

	for i := 1; i <= 3; i++ {
		// wg.Add(1)
		// go func ()  {
		// 	defer wg.Done()
		// 	worker(i)
		// }()

		wg.Go(func () {worker(i)})
	}

	wg.Wait()
	fmt.Println("All workers finished")
}
