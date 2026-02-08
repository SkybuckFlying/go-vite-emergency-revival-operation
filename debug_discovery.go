package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io/ioutil"
	"net/http"
	"os"

	"github.com/vitelabs/go-vite/v2/net/vnode"
)

// Request structure matches net/discovery/booter.go
type Request struct {
	Node  *vnode.Node `json:"node"`
	Count int         `json:"count"`
}

// Result structure matches net/discovery/booter.go
type Result struct {
	Code    int      `json:"code"`
	Message string   `json:"message"`
	Data    []string `json:"data"`
}

func main() {
	// 1. The URL of your discovery server
	url := "https://vitebootnodes.skybuck2000-a8d.workers.dev/"

	fmt.Printf("Testing connection to: %s\n", url)

	// 2. Prepare the dummy node data for registration
	// We use the full ID and address format that Vite expects
	id, _ := vnode.Hex2NodeID("abcdef0123456789abcdef0123456789abcdef0123456789abcdef0123456789")
	
	// Create the node object
	// IMPORTANT: Setting net to 1 (MainNet)
	node := &vnode.Node{
		ID: id,
		Net: 1, 
	}
	
	// Set the address (simulating the PublicAddress from config)
	// We'll leave it empty to test my "Smart IP Detection"
	// ep, _ := vnode.ParseEndPoint("1.2.3.4:8483")
	// node.EndPoint = ep

	reqBody := Request{
		Node:  node,
		Count: 5,
	}

	// 3. Convert to JSON
	jsonReq, err := json.MarshalIndent(reqBody, "", "  ")
	if err != nil {
		fmt.Printf("Error marshaling request: %v\n", err)
		os.Exit(1)
	}

	fmt.Println("\n--- REQUEST BODY ---")
	fmt.Println(string(jsonReq))

	// 4. Send the POST request
	resp, err := http.Post(url, "application/json", bytes.NewBuffer(jsonReq))
	if err != nil {
		fmt.Printf("\nHTTP ERROR: %v\n", err)
		os.Exit(1)
	}
	defer resp.Body.Close()

	fmt.Printf("\nHTTP STATUS: %s\n", resp.Status)

	// 5. Read the response
	body, err := ioutil.ReadAll(resp.Body)
	if err != nil {
		fmt.Printf("Error reading response: %v\n", err)
		os.Exit(1)
	}

	fmt.Println("\n--- RAW RESPONSE ---")
	fmt.Println(string(body))

	// 6. Parse the result to see if Vite can understand it
	var result Result
	err = json.Unmarshal(body, &result)
	if err != nil {
		fmt.Printf("Error parsing JSON response: %v\n", err)
		os.Exit(1)
	}

	if result.Code == 0 {
		fmt.Println("\n✅ SUCCESS: The discovery server responded correctly!")
		fmt.Printf("Found %d nodes in discovery list.\n", len(result.Data))
		for i, nodeUri := range result.Data {
			fmt.Printf(" [%d] %s\n", i, nodeUri)
		}
	} else {
		fmt.Printf("\n❌ SERVER ERROR: Code %d, Message: %s\n", result.Code, result.Message)
	}
}
