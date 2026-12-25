package main

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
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
		Name:           "example-client",                       // required for logging and tracing
		BaseURL:        server.URL,                             // optional parameters
		Timeout:        time.Millisecond * time.Duration(2000), // transmission timeout
		ConnectTimeout: time.Millisecond * time.Duration(5000), // socket timeout
		ContentType:    rest.FORM,                              // rest.JSON by default
	}

	values := url.Values{}
	values.Set("key1", "value1")
	values.Set("key2", "value2")

	response := client.PostWithContext(context.Background(), "/post", values)
	if response.Err != nil {
		return fmt.Errorf("error: %w", response.Err)
	}

	// Check status code and handle errors accordingly or response.IsOk()
	if response.StatusCode != http.StatusOK {
		return fmt.Errorf("status: %d, body: %s", response.StatusCode, response.String())
	}

	var formResponse FormResponse
	if err := response.FillUp(&formResponse); err != nil {
		return fmt.Errorf("error: %w", err)
	}

	fmt.Printf("Form:         %v\n", formResponse.Form)
	fmt.Printf("Content-Type: %s\n", formResponse.Headers.Get(rest.CanonicalContentTypeHeader))

	return nil
}

// FormResponse is the body httpbin returns for POST /post.
type FormResponse struct {
	Args    url.Values  `json:"args"`
	Files   url.Values  `json:"files"`
	Form    url.Values  `json:"form"`
	Headers http.Header `json:"headers"`
	JSON    any         `json:"json"`
	Data    string      `json:"data"`
	Method  string      `json:"method"`
	Origin  string      `json:"origin"`
	URL     string      `json:"url"`
}
