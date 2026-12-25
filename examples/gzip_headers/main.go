package main

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"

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

	client := &rest.Client{
		Name:           "gzip-headers-client",
		BaseURL:        server.URL,
		EnableGzip:     true,
		DefaultHeaders: http.Header{"Accept-Encoding": []string{"gzip"}},
	}

	headers := make(http.Header)
	headers.Set("X-Custom", "demo")

	response := client.GetWithContext(context.Background(), "/gzip", headers)
	if response.Err != nil {
		return fmt.Errorf("error: %w", response.Err)
	}

	if response.StatusCode != http.StatusOK {
		return fmt.Errorf("status: %d, body: %s", response.StatusCode, response.String())
	}

	fmt.Println("Content-Encoding:", response.Header.Get("Content-Encoding"))
	fmt.Println("Body:", response.String())

	return nil
}
