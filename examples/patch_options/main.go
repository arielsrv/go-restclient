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
	ctx := context.Background()

	// Local httpbin server (github.com/mccutchen/go-httpbin), so the example runs offline.
	server := httptest.NewServer(httpbin.New())
	defer server.Close()

	client := &rest.Client{
		Name:        "patch-options-client",
		BaseURL:     server.URL,
		ContentType: rest.JSON,
	}

	// PATCH example
	patchData := map[string]string{"field": "new value"}
	response := client.PatchWithContext(ctx, "/patch", patchData)
	if response.Err != nil {
		return fmt.Errorf("PATCH error: %w", response.Err)
	}

	if response.StatusCode != http.StatusOK {
		return fmt.Errorf("PATCH status: %d", response.StatusCode)
	}

	fmt.Println("PATCH status:", response.StatusCode)
	fmt.Println("PATCH body:", response.String())

	// OPTIONS example
	response = client.OptionsWithContext(ctx, "/patch")
	if response.Err != nil {
		return fmt.Errorf("OPTIONS error: %w", response.Err)
	}

	fmt.Println("OPTIONS status:", response.StatusCode)
	fmt.Println("OPTIONS Allow methods:", response.Header.Get("Allow"))

	return nil
}
