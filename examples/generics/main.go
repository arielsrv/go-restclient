package main

import (
	"fmt"
	"os"
	"time"

	"github.com/arielsrv/go-restclient/examples/internal/fakeapi"
	"github.com/arielsrv/go-restclient/rest"
)

type UserResponse struct {
	Name   string `json:"name"`
	Email  string `json:"email"`
	Gender string `json:"gender"`
	Status string `json:"status"`
	ID     int    `json:"id"`
}

func main() {
	if err := run(); err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
}

func run() error {
	// Local stand-in for the public API (see examples/internal/fakeapi), so the example runs offline.
	server := fakeapi.NewServer()
	defer server.Close()

	// Create a new REST client with custom settings
	client := &rest.Client{
		BaseURL:        server.URL + "/public/v2",
		Timeout:        time.Millisecond * 5000,
		ConnectTimeout: time.Millisecond * 5000,
		ContentType:    rest.JSON,
		Name:           "example-client",
	}

	// Make a GET request
	response := client.Get("/users")
	if response.Err != nil {
		return fmt.Errorf("error: %w", response.Err)
	}

	// Check status code and handle errors accordingly or response.IsOk()
	if !response.IsOk() {
		return fmt.Errorf("status: %d, body: %s", response.StatusCode, response.String())
	}

	// Typed fill up
	usersResponse, err := rest.Deserialize[[]UserResponse](response)
	if err != nil {
		return fmt.Errorf("error: %w", err)
	}

	// Print the users
	for i := range usersResponse {
		fmt.Printf("User: %v\n", usersResponse[i])
	}

	return nil
}
