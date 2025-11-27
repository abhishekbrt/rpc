package main

import (
	"encoding/gob"
	"fmt"
	"net"
	"time"
)

// The Contract (Shared Data Structure)
type Args struct {
	A, B int
}

// envelop that hold either answer of error
type Response struct {
	Value int
	Error string
}

func main() {
	// 1. Open the "Loading Dock" (Listen on port 8080)
	listener, err := net.Listen("tcp", ":8080")
	if err != nil {
		fmt.Println("Error listening:", err)
		return
	}
	// Close the listener when the application stops
	defer listener.Close()

	fmt.Println("Server is listening on port 8080...")

	for {
		// 2. Wait for a connection (This blocks until a client calls)
		conn, err := listener.Accept()
		if err != nil {
			fmt.Println("Error accepting:", err)
			return
		}
		defer conn.Close() // Close the individual connection when done

		fmt.Println("New client connected:", conn.RemoteAddr())
		go handleConnection(conn)
	}

}

func handleConnection(conn net.Conn) {

	defer conn.Close()
	conn.SetReadDeadline(time.Now().Add(3 * time.Second))
	//decode the incoming data
	decoder := gob.NewDecoder(conn)
	encoder := gob.NewEncoder(conn)

	// infinite for loop for listening for multiple request
	for {
		var args Args
		err := decoder.Decode(&args)
		if err != nil {
			if err.Error() == "EOF" {
				fmt.Println("client disconnected safely")
			} else {
				fmt.Println("Decode error: ", err)
			}

			return
		}

		fmt.Printf("Received request: %d + %d\n", args.A, args.B)
		var resp Response
		if args.B == 0 {
			fmt.Println("Client requested / 0. Sending error.")
			resp.Error = "Can't divide by zero"
		} else {
			resp.Value = args.A / args.B
			fmt.Printf("Calculated %d / %d = %d\n", args.A, args.B, resp.Value)
		}

		// 5. Send the result back (Marshalling)

		err = encoder.Encode(resp)
		if err != nil {
			fmt.Println("Encode error:", err)
			return
		}
	}

}
