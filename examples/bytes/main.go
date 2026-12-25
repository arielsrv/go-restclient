package main

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"time"

	"github.com/mccutchen/go-httpbin/v2/httpbin"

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

	// Local httpbin server (github.com/mccutchen/go-httpbin), so the example runs offline.
	server := httptest.NewServer(httpbin.New())
	defer server.Close()

	// Create a new REST client with custom settings
	client := &rest.Client{
		Name:           "example-client",                       // required for logging and tracing
		BaseURL:        server.URL,                             // optional parameters
		Timeout:        time.Millisecond * time.Duration(2000), // transmission timeout
		ConnectTimeout: time.Millisecond * time.Duration(5000), // socket timeout
	}

	for _, apiURL := range []string{
		fmt.Sprintf("/bytes/%d", 1*rest.MB),
		fmt.Sprintf("/stream-bytes/%d", 1*rest.MB),
	} {
		response := client.GetWithContext(ctx, apiURL)
		if response.Err != nil {
			return fmt.Errorf("error: %w", response.Err)
		}

		// Check status code and handle errors accordingly or response.IsOk()
		if response.StatusCode != http.StatusOK {
			return fmt.Errorf("status: %d, body: %s", response.StatusCode, response.String())
		}

		fmt.Printf("GET %s → %d bytes\n", apiURL, len(response.String()))
	}

	return nil
}
