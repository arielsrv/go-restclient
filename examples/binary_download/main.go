package main

import (
	"context"
	"fmt"
	"net/http/httptest"
	"os"
	"time"

	"github.com/mccutchen/go-httpbin/v2/httpbin"

	"github.com/arielsrv/go-restclient/rest"
)

func main() {
	// Local httpbin server (github.com/mccutchen/go-httpbin), so the example runs offline.
	server := httptest.NewServer(httpbin.New())
	defer server.Close()

	client := &rest.Client{
		Name:    "binary-download-client",
		BaseURL: server.URL,
		Timeout: time.Second * 10,
	}

	response := client.GetWithContext(context.Background(), "/bytes/1024")
	if response.Err == nil {
		err := os.WriteFile("output.bin", []byte(response.String()), 0o600)
		if err != nil {
			fmt.Println("Error saving file:", err)
		} else {
			fmt.Println("File saved as output.bin")
		}
	} else {
		fmt.Println("Error in download:", response.Err)
	}
}
