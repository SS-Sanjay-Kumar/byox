package main

import (
	"errors"
	"fmt"
	"io"
	"net"
	"os"
	"time"
)

func main() {
	// handles: socket() -> bind() -> listen()
	listener, err := net.Listen("tcp", ":9000")
	// note: Listen() automatically sets SO_REUSEADDR on Unix-like systems, so I dont need to configure it manually
	// * What does SO_REUSEADDR do: usually it takes around 60s for a address to be free after a program uses it (this is know as time wait)
	// * setting this option allows us to bypass this and use the address (bind()) instantly instead of getting a address already in use error
	if err != nil {
		fmt.Println("Error in creating server at port 9000\n", err)
		return // I should return when the listen() fails
	}
	defer listener.Close()

	for {
		// handles: accept()
		conn, err := listener.Accept()

		if err != nil {
			fmt.Println("Error in accepting and handing off the client\n", err)
			return
		}

		// send() and receive()
		go echo(conn)
	}

}

func echo(conn net.Conn) {
	defer conn.Close() // close the conn here so each goroutine cleans up its own connection

	// make a slice of type byte {0 to 255} (0 as default value) and a size of 1024
	buffer := make([]byte, 1024)

	for {
		// move the deadline here cause it only disconnects the client if it stays silent was 10s
		// before it would timeout every 10s (which is not what we want)
		conn.SetReadDeadline(time.Now().Add(10 * time.Second))

		nBytes, readError := conn.Read(buffer)

		if nBytes > 0 {
			if _, writeError := conn.Write(buffer[:nBytes]); writeError != nil {
				fmt.Println("[func echo] Error writing data\n", writeError)
				return
			}
		}

		if readError != nil {
			if errors.Is(readError, io.EOF) {
				return
			} else if errors.Is(readError, os.ErrDeadlineExceeded) {
				fmt.Println("i/o timeout", readError)
				return
			}
			fmt.Println("Error reading data: ", readError)
			return
		}
	}
}
