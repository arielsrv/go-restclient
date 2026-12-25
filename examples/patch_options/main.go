package main

import (
	"context"
	"fmt"
	"net/http/httptest"

	"github.com/mccutchen/go-httpbin/v2/httpbin"

	"github.com/arielsrv/go-restclient/rest"
)

func main() {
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
	response := client.PatchWithContext(context.Background(), "/patch", patchData)
	fmt.Println("PATCH status:", response.StatusCode)
	fmt.Println("PATCH body:", response.String())

	// OPTIONS example
	response = client.OptionsWithContext(context.Background(), "/patch")
	fmt.Println("OPTIONS Allow methods:", response.Header.Get("Allow"))
}
