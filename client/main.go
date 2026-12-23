package main

import (
	"fmt"
	"net"
)

func main() {
	// connect to tcp server
	conn, err := net.Dial("tcp", "localhost:8080")

	if err != nil {
		fmt.Println("Error while connecting to the server, ", err)
		return
	}

	defer conn.Close() // defer keyword will execute at the last after code ends, arguments are defined on spot

	_, _ = fmt.Fprintf(conn, "Hello server!")

	// read from server
	buffer := make([]byte, 1024)
	n, err := conn.Read(buffer)
	if err != nil {
		fmt.Println("Error reading response: ", err)
		return
	}

	fmt.Println("server response: ", string(buffer[:n]))
}
