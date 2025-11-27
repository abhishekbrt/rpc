package main

import (
	"encoding/gob"
	"errors"
	"fmt"
	"net"
	"os"
)

// The Contract (Shared Data Structure)
type Args struct {
	A, B int
}

// the envelope the hold either answer or error
type Response struct {
	Value int
	Error string
}

// The Client Stub (The Proxy)
type ClientStub struct {
	conn    net.Conn
	decoder *gob.Decoder
	encoder *gob.Encoder
}

// Constructor to establish connection
func NewClient(address string) (*ClientStub, error) {
	conn, err := net.Dial("tcp", address)
	if err != nil {
		return nil, err
	}
	return &ClientStub{
		conn:    conn,
		decoder: gob.NewDecoder(conn),
		encoder: gob.NewEncoder(conn),
	}, nil
}

// The "Fake" Local Method
func (s *ClientStub) Divide(a, b int) (int, error) {
	// 1. Encode (Send arguments)
	args := Args{A: a, B: b}
	if err := s.encoder.Encode(args); err != nil {
		return 0, err
	}

	// 2. Decode (Wait for reply)
	var resp Response
	if err := s.decoder.Decode(&resp); err != nil {
		return 0, err
	}

	if resp.Error != "" {
		return 0, errors.New(resp.Error)
	}

	return resp.Value, nil
}

func main() {
	// A. Connect to the Server
	client, err := NewClient("localhost:8080")
	if err != nil {
		fmt.Println("Error connecting:", err)
		os.Exit(1)
	}
	defer client.conn.Close()

	fmt.Println("Connected to server!")

	// B. Make the "Remote" Call

	a := 10
	b := 0
	fmt.Printf("Requesting Add(%d, %d)...\n", a, b)
	result, err := client.Divide(a, b)
	if err != nil {
		fmt.Println("RPC Error:", err)
		return
	}
	// C. Success
	fmt.Printf("Result: %d\n", result)

}
