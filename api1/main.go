package main

import (
	"bytes"
	"fmt"
	"io"
	"log"
	"net/http"
)

// api1GetHandler waits for a GET request, then calls API 2's POST route.
func api1GetHandler(w http.ResponseWriter, r *http.Request) {
	// 1. Accept GET request (from user's curl)
	if r.Method != http.MethodGet {
		http.Error(w, "Only GET method is allowed", http.StatusMethodNotAllowed)
		return
	}

	log.Println("API 1 (GET /api1/call-post) received, will call API 2's POST route...")

	// 2. Define the data we will POST to API 2
	postData := []byte(`{"message": "Hello from API 1 via GET"}`)
	api2URL := "http://localhost:8081/api2/post-data"

	// 3. Create and send the POST request to API 2
	resp, err := http.Post(api2URL, "application/json", bytes.NewBuffer(postData))
	if err != nil {
		http.Error(w, "Failed to call API 2: "+err.Error(), http.StatusInternalServerError)
		return
	}
	defer resp.Body.Close()

	// 4. Read the response from API 2
	api2Body, err := io.ReadAll(resp.Body)
	if err != nil {
		http.Error(w, "Failed to read response from API 2", http.StatusInternalServerError)
		return
	}

	// 5. Send API 2's response back to the user
	fmt.Fprintf(w, "API 1 (GET) called API 2. \nAPI 2 responded with: %s", string(api2Body))
}

// api1PostHandler waits for a POST request, then calls API 2's GET route.
func api1PostHandler(w http.ResponseWriter, r *http.Request) {
	// 1. Accept POST request (from user's curl)
	if r.Method != http.MethodPost {
		http.Error(w, "Only POST method is allowed", http.StatusMethodNotAllowed)
		return
	}
	// We can optionally read the body from the user's curl, but we won't use it.
	userBody, _ := io.ReadAll(r.Body)
	r.Body.Close()
	log.Printf("API 1 (POST /api1/call-get) received data: %s. Will call API 2's GET route...", string(userBody))

	// 2. Define the URL for API 2's GET route
	api2URL := "http://localhost:8081/api2/get-data"

	// 3. Create and send the GET request to API 2
	resp, err := http.Get(api2URL)
	if err != nil {
		http.Error(w, "Failed to call API 2: "+err.Error(), http.StatusInternalServerError)
		return
	}
	defer resp.Body.Close()

	// 4. Read the response from API 2
	api2Body, err := io.ReadAll(resp.Body)
	if err != nil {
		http.Error(w, "Failed to read response from API 2", http.StatusInternalServerError)
		return
	}

	// 5. Send API 2's response back to the user
	fmt.Fprintf(w, "API 1 (POST) called API 2. \nAPI 2 responded with: %s", string(api2Body))
}

func main() {
	// Route 1 for API 1
	http.HandleFunc("/api1/call-post", api1GetHandler)
	// Route 2 for API 1
	http.HandleFunc("/api1/call-get", api1PostHandler)
	log.Println("API 1 (Caller) listening on :8080...")
	// Start server on port 8080
	if err := http.ListenAndServe(":8080", nil); err != nil {
		log.Fatal(err)
	}
}

