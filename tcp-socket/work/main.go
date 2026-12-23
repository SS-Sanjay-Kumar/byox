package main

import (
	"fmt"
	"net"
	"time"
)

func main() {
	// handles: socket() -> bind() -> listen()
	listener, err := net.Listen("tcp", ":9000")
	if err != nil {
		fmt.Println("Error in creating server at port 9000")
		return
	}
	defer listener.Close()

	for {
		// handles: accept()
		conn, err := listener.Accept()
		// in an infinite loop defer will never execute, so closing it inside the err block
		if err != nil {
			fmt.Println("Error in accepting and handing off the client")
			return
		}

		// send() and receive()
		conn.SetDeadline(time.Now().Add(10* time.Second))
		
		conn.Read()
		msg := []byte{1, 0, 2, 3}
		random_number, err := conn.Write(msg)

		if err!=nil {
			fmt.Println("Error sending data to the client")
			conn.Close()
			break
		}
		fmt.Println("random number from conn.Write", random_number)

		// I dont know what to do with read, I am completely lost
	}

}
