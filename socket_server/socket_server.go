package socketserver

import (
	"fmt"
	"net"
	"os"
)

func WriteToSocket(conn net.Conn, buffer []byte) error {
	// Write data to the socket
	_, err := conn.Write(buffer)
	if err != nil {
		fmt.Println("Error writing to socket:", err)
		return err
	}

	return nil
}

func ReadFromSocket(conn net.Conn, buffer []byte) {
	_, err := conn.Read(buffer)
	if err != nil {
		fmt.Println("Error reading data:", err)
		return
	}
	// fmt.Println("Received data:", string(buffer))
}

func Socket_Server_Start(socketpath string) net.Conn {
	// Define the socket file path
	socketPath := "../runtime_master_dds/build/http_socket"

	// Remove the socket file if it already exists
	os.Remove(socketPath)

	// Create a Unix listener
	listener, err := net.Listen("unix", socketPath)
	if err != nil {
		fmt.Println("Error creating listener:", err)
		return nil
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

		// Handle incoming connection here
		fmt.Println("Accepted connection")
		return conn
	}
}
