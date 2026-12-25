package main

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"

	"github.com/mccutchen/go-httpbin/v2/httpbin"

	"github.com/arielsrv/go-restclient/rest"
)

func main() {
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
	fmt.Println("Content-Encoding:", response.Header.Get("Content-Encoding"))
	fmt.Println("Body:", response.String())
}
