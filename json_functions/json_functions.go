package jsonfunctions

import (
	"encoding/json"
	"fmt"

	"github.com/buger/jsonparser"
)

func Construct_Container_Command_JSON(nodeID, messageType, containerName, action string) (string, error) {
	// Create a map to represent the JSON object
	jsonObject := map[string]interface{}{
		"Node_ID":        nodeID,
		"Message_Type":   messageType,
		"Container_Name": containerName,
		"Action":         action,
	}

	// Convert the map to a JSON string
	jsonString, err := json.Marshal(jsonObject)
	if err != nil {
		fmt.Println("Error in function:", err)
		return "", err
	}

	return string(jsonString), nil
}

func Parse_Container_Response_JSON(buffer []byte) (string, string, string, string, string, error) {

	var parsedNodeID, parsedMessageType, parsedContainerName, parsedAction, parsedResponse string

	var err error

	parsedNodeID, err = jsonparser.GetString(buffer, "Node_ID")
	if err != nil {
		return "", "", "", "", "", fmt.Errorf("Error parsing Node_ID: %v", err)
	}

	parsedMessageType, err = jsonparser.GetString(buffer, "Message_Type")
	if err != nil {
		return "", "", "", "", "", fmt.Errorf("Error parsing Message_Type: %v", err)
	}
	if parsedMessageType != "container_command_response" {
		return "", "", "", "", "", fmt.Errorf("Not a response message: %v", err)
	}

	parsedContainerName, err = jsonparser.GetString(buffer, "Container_Name")
	if err != nil {
		return "", "", "", "", "", fmt.Errorf("Error parsing Container_Name: %v", err)
	}

	parsedAction, err = jsonparser.GetString(buffer, "Action")
	if err != nil {
		return "", "", "", "", "", fmt.Errorf("Error parsing Action: %v", err)
	}

	parsedResponse, err = jsonparser.GetString(buffer, "Response")
	if err != nil {
		return "", "", "", "", "", fmt.Errorf("Error parsing Response: %v", err)
	}

	return parsedNodeID, parsedMessageType, parsedContainerName, parsedAction, parsedResponse, nil
}
