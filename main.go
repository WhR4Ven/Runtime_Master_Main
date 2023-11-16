package main

import (
	"fmt"

	jsonfunctions "gitlab.ika.rwth-aachen.de/container_runtime/runtime_master_main.git/json_functions"
	socketserver "gitlab.ika.rwth-aachen.de/container_runtime/runtime_master_main.git/socket_server"
)

func main() {
	socketpath := "../runtime_master_dds/build/http_socket"
	buffer := make([]byte, 4096)

	conn := socketserver.Socket_Server_Start(socketpath)
	defer conn.Close()

	for {
		fmt.Println("enter Node_ID")
		var nodeID string
		fmt.Scanln(&nodeID)

		messageType := "container_command"

		fmt.Println("enter Container_Name")
		var containerName string
		fmt.Scanln(&containerName)

		fmt.Println("enter Action")
		var action string
		fmt.Scanln(&action)

		jsonstring, err := jsonfunctions.Construct_Container_Command_JSON(nodeID, messageType, containerName, action)

		if err == nil {
			fmt.Println("Sending data:", jsonstring)
		}
		socketserver.WriteToSocket(conn, []byte(jsonstring))

		// Read and process data from the connection
		// Reset the buffer to zero by reassigning a new zero-initialized slice
		buffer = make([]byte, len(buffer))
		socketserver.ReadFromSocket(conn, buffer)

		fmt.Println("Received data:", string(buffer))

		// Parse the JSON data
		parsedNodeID, parsedMessageType, parsedContainerName, parsedAction, parsedResponse, err := jsonfunctions.Parse_Container_Response_JSON(buffer)

		// Print the parsed values
		fmt.Println("")
		fmt.Println("Node_ID:", parsedNodeID)
		fmt.Println("Message_Type:", parsedMessageType)
		fmt.Println("Container_Name:", parsedContainerName)
		fmt.Println("Action:", parsedAction)
		fmt.Println("Response:", parsedResponse)
		fmt.Println("")

		// fmt.Println("Received data:", string(buffer))
	}
}
