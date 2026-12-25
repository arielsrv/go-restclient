package main

import (
	"context"
	"errors"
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
	// It serves the page with an ETag and answers 304 Not Modified when the client revalidates it.
	server := fakeapi.NewServer()
	defer server.Close()

	pageURL := server.URL + fakeapi.PagePath

	client := &rest.Client{
		Name:           "html-client",
		Timeout:        1000 * time.Millisecond,
		ConnectTimeout: 2000 * time.Millisecond,
		EnableGzip:     true,
		EnableCache:    true,
	}

	response1, err := get(ctx, client, pageURL)
	if err != nil {
		return err
	}
	fmt.Printf("Response cached: %t\n", response1.Cached())

	// Give the cache time to asynchronously commit the entry.
	time.Sleep(time.Millisecond * 100)

	// The server answers 304 Not Modified, so the client returns the cached response.
	response2, err := get(ctx, client, pageURL)
	if err != nil {
		return err
	}
	fmt.Printf("Response cached: %t\n", response2.Cached())

	if !response2.Cached() {
		return errors.New("expected the second response to come from the cache")
	}

	return nil
}

func get(ctx context.Context, client *rest.Client, url string) (*rest.Response, error) {
	response := client.GetWithContext(ctx, url)

	switch {
	case response.Err != nil:
		return nil, fmt.Errorf("error: %w", response.Err)
	case response.StatusCode != http.StatusOK:
		return nil, fmt.Errorf("status_code: %d, reason: %s", response.StatusCode, response.String())
	}

	return response, nil
}
