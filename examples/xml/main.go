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
	// Local stand-in for the public API (see examples/internal/fakeapi), so the example runs offline.
	server := fakeapi.NewServer()
	defer server.Close()

	httpClient := &rest.Client{
		BaseURL:        server.URL + "/public/v2",
		Timeout:        time.Millisecond * 2000,
		ConnectTimeout: time.Millisecond * 5000,
		ContentType:    rest.XML,
	}

	var usersResponse struct {
		XMLName string `xml:"objects"`
		List    []struct {
			Name   string `xml:"name"`
			Email  string `xml:"email"`
			Gender string `xml:"gender"`
			Status string `xml:"status"`
			ID     int    `xml:"id"`
		} `xml:"object"`
	}

	response := httpClient.GetWithContext(context.Background(), "/users.xml")
	if response.Err != nil {
		return fmt.Errorf("error: %w", response.Err)
	}

	if response.StatusCode != http.StatusOK {
		return fmt.Errorf("status: %d, body: %s", response.StatusCode, response.String())
	}

	if err := response.FillUp(&usersResponse); err != nil {
		return fmt.Errorf("error: %w", err)
	}

	for i := range usersResponse.List {
		fmt.Printf("User: %v\n", usersResponse.List[i])
	}

	return nil
}
