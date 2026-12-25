package main

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"slices"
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
		ContentType:    rest.JSON,                              // rest.JSON by default (rest.XML, rest.FORM, etc.)
		Timeout:        time.Millisecond * time.Duration(2000), // transmission timeout
		ConnectTimeout: time.Millisecond * time.Duration(5000), // socket timeout
		EnableCache:    true,                                   // Last-Modified, Expires & ETag headers are disabled by default
		EnableGzip:     true,
		// CustomPool: &rest.CustomPool{ // for fine-tuning the connection pool
		//	Transport: &http.Transport{
		//		IdleConnTimeout:       time.Duration(2000) * time.Millisecond,
		//		ResponseHeaderTimeout: time.Duration(2000) * time.Millisecond,
		//		MaxIdleConnsPerHost:   10,
		//	},
		// },
		// BasicAuth: &rest.BasicAuth{
		//	Username: "your_username",
		//	Password: "your_password",
		// },
		// OAuth: &rest.OAuth{
		//	ClientID:     "your_client_id",
		//	ClientSecret: "your_client_secret",
		//	TokenURL:     "https://oauth.gorest.co.in/oauth/token",
		//	AuthStyle:    rest.AuthStyleInHeader,
		// },
		// EnableTrace:    true,
		// UserAgent:      "<Your User Agent>",
		// DisableTimeout: false,
		// FollowRedirect: false,
	}

	// Set headers for the request (optional)
	headers := make(http.Header)
	headers.Add("My-Custom-Header", "My-Custom-Value")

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
	for user := range slices.Values(users) {
		fmt.Printf("User: %d, Name: %s, Email: %s\n", user.ID, user.Name, user.Email)
	}

	return nil
}
