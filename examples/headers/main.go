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
	// Local httpbin server (github.com/mccutchen/go-httpbin), so the example runs offline.
	server := httptest.NewServer(httpbin.New())
	defer server.Close()

	// Create a new REST client with custom settings
	client := &rest.Client{
		Name:        "httpbin-client", // required for logging and tracing
		ContentType: rest.JSON,        // rest.JSON by default
		Timeout:     time.Duration(5000) * time.Millisecond,
		BaseURL:     server.URL,
		EnableGzip:  true, // enable gzip compression by default (optionally enable it)
		DefaultHeaders: http.Header{
			"Accept-Encoding": []string{"gzip"},
		}, // default Accept-Encoding header (optionally customize it)
	}

	// Enable gzip compression for the request (or use EnableGzip option in the client settings)
	headers := make(http.Header)
	headers.Add("Accept-Encoding", "gzip")
	headers.Add("My-Header-1", "value1")
	headers.Add("My-Header-1", "value2")
	headers.Add("My-Header-2", "value2")

	// Make a GET request (context optional)
	response := client.GetWithContext(context.Background(), "/gzip", headers)
	if response.Err != nil {
		return fmt.Errorf("error: %w", response.Err)
	}

	// Check status code and handle errors accordingly or response.IsOk()
	if response.StatusCode != http.StatusOK {
		return fmt.Errorf("status: %d, body: %s", response.StatusCode, response.String())
	}

	var httpResponse HTTPResponse
	if err := response.FillUp(&httpResponse); err != nil {
		return fmt.Errorf("error: %w", err)
	}

	fmt.Printf("Response: %+v\n", httpResponse)

	return nil
}

// HTTPResponse is the body httpbin returns for GET /gzip.
type HTTPResponse struct {
	Headers http.Header `json:"headers"`
	Method  string      `json:"method"`
	Origin  string      `json:"origin"`
	Gzipped bool        `json:"gzipped"`
}
