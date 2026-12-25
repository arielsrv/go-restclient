package main

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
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

	client := &rest.Client{
		Name:    "binary-download-client",
		BaseURL: server.URL,
		Timeout: time.Second * 10,
	}

	response := client.GetWithContext(context.Background(), "/bytes/1024")
	if response.Err != nil {
		return fmt.Errorf("error in download: %w", response.Err)
	}

	if response.StatusCode != http.StatusOK {
		return fmt.Errorf("status: %d", response.StatusCode)
	}

	path := filepath.Join(os.TempDir(), "output.bin")
	if err := os.WriteFile(path, []byte(response.String()), 0o600); err != nil {
		return fmt.Errorf("error saving file: %w", err)
	}

	fmt.Printf("File saved as %s (%d bytes)\n", path, len(response.String()))

	return nil
}
