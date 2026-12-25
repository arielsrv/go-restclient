package main

import (
	"context"
	"errors"
	"fmt"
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
	// Local server whose /slow endpoint answers after fakeapi.SlowDelay (2s),
	// longer than the client timeout below.
	server := fakeapi.NewServer()
	defer server.Close()

	client := &rest.Client{
		Name:    "timeout-client",
		BaseURL: server.URL,
		Timeout: 500 * time.Millisecond,
	}

	response := client.GetWithContext(context.Background(), fakeapi.SlowPath)
	if response.Err == nil {
		return fmt.Errorf("expected a timeout, got status %d", response.StatusCode)
	}

	fmt.Printf("Network error: %v\n", response.Err)

	if !errors.Is(response.Err, context.DeadlineExceeded) && !isTimeout(response.Err) {
		return fmt.Errorf("expected a timeout error, got: %w", response.Err)
	}

	return nil
}

func isTimeout(err error) bool {
	var timeoutErr interface{ Timeout() bool }

	return errors.As(err, &timeoutErr) && timeoutErr.Timeout()
}
