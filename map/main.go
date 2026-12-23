package main

import "fmt"

func main() {
	// key -> value

	m := map[string]int{
		"xyz": 10,
		"abc": 20,
	}

	fmt.Println(m["xyz"]) 
	fmt.Println(m["pqr"]) //default value = 0
	value, ok := m["pqr"]
	fmt.Println(value, ok) // 0 false
	m["def"] = 30 

	n := map[int]bool{}
	n[1] = true
	n[2] = false
	fmt.Println(n[1], n[2])
	delete(n, 1)
	delete(m, "xyz")
}