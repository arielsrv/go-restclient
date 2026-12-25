package main

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"time"

	"github.com/arielsrv/go-restclient/examples/internal/fakeapi"
	"github.com/arielsrv/go-restclient/rest"
)

func main() {
	if err := run(); err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
}

func run() error {
	ctx := context.Background()

	// Local stand-in for the public API (see examples/internal/fakeapi), so the example runs offline.
	server := fakeapi.NewServer()
	defer server.Close()

	// Create a new REST client with custom settings
	client := &rest.Client{
		Name:           "example-client",                       // required for logging and tracing
		BaseURL:        server.URL + "/public/v2",              // optional parameters
		ContentType:    rest.JSON,                              // rest.JSON by default
		Timeout:        time.Millisecond * time.Duration(2000), // transmission timeout
		ConnectTimeout: time.Millisecond * time.Duration(5000), // socket timeout
		DefaultHeaders: http.Header{
			"X-Static-Header": {"My-Static-Value"}, // Add custom headers to the request
		},
	}

	// Set headers for the request (optional)
	headers := make(http.Header)
	headers.Set("My-Dynamic-Header-1", "My-Dynamic-Value-1")
	headers.Set("My-Dynamic-Header-2", "My-Dynamic-Value-2")

	// Make a GET request (context optional)
	response := client.GetWithContext(ctx, "/users", headers)
	if response.Err != nil {
		return fmt.Errorf("error: %w", response.Err)
	}

	// Check status code and handle errors accordingly or response.IsOk()
	if response.StatusCode != http.StatusOK {
		return fmt.Errorf("status: %d, body: %s", response.StatusCode, response.String())
	}

	// Untyped fill up
	var users []struct {
		ID    int    `json:"id"`
		Name  string `json:"name"`
		Email string `json:"email"`
	}

	// Untyped fill up or typed with rest.Deserialize[struct | []struct](response)
	if err := response.FillUp(&users); err != nil {
		return fmt.Errorf("error: %w", err)
	}

	// Print the users
	for i := range users {
		fmt.Printf("User: %d, Name: %s, Email: %s\n", users[i].ID, users[i].Name, users[i].Email)
	}

	return nil
}
