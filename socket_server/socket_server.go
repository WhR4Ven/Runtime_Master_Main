package socketserver

import (
	"fmt"
	"net"
	"os"
)

func handleConnection(conn net.Conn) {
	defer conn.Close()

	// Handle incoming connection here
	fmt.Println("Accepted connection")

	// Read and process data from the connection
	buffer := make([]byte, 4096)
	for true {
		// Reset the buffer to zero by reassigning a new zero-initialized slice
		buffer = make([]byte, len(buffer))

		_, err := conn.Read(buffer)
		if err != nil {
			fmt.Println("Error reading data:", err)
			return
		}
		fmt.Println("Received data:", string(buffer))
	}
}

func Socket_Server_Start() {
	// Define the socket file path
	socketPath := "../runtime_master_dds/build/http_socket"

	// Remove the socket file if it already exists
	os.Remove(socketPath)

	// Create a Unix listener
	listener, err := net.Listen("unix", socketPath)
	if err != nil {
		fmt.Println("Error creating listener:", err)
		return
	}
	defer listener.Close()

	fmt.Println("Server listening on", socketPath)

	for {
		// Accept incoming connections
		conn, err := listener.Accept()
		if err != nil {
			fmt.Println("Error accepting connection:", err)
			continue
		}

		// Handle each connection in a separate goroutine
		go handleConnection(conn)
	}
}
