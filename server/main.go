package main

import (
	"fmt"
	"net"
)

func main() {
	listener, err := net.Listen("tcp", ":8080")
	if err != nil {
		fmt.Println("Error starting server: ", err)
	}
	defer listener.Close()
	
	fmt.Println("Server is listening on port 8080")
	
	for {
		conn, err := listener.Accept()
		if err != nil {
			fmt.Println("Error accepting connection: ", err)
			continue
		}
		
		go handleConnection(conn)
	}
}

func handleConnection(conn net.Conn){
	defer conn.Close()

	buffer := make([]byte , 1024)
	n, _ := conn.Read(buffer)

	fmt.Println("Received: ", string(buffer[:n]))
	fmt.Fprintf(conn, "Hello client, you sent %d bytes.\n", n)
}