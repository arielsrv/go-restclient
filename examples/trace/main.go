package main

import (
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	"math/big"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"os/signal"
	"runtime"
	"syscall"
	"time"

	"github.com/mccutchen/go-httpbin/v2/httpbin"
	"github.com/prometheus/client_golang/prometheus/promhttp"

	"github.com/arielsrv/go-restclient/rest"
)

func init() {
	numCPU := max(runtime.NumCPU()-1, 1)
	runtime.GOMAXPROCS(numCPU)
	fmt.Printf("using %d CPU cores\n", numCPU)
}

func main() {
	// Runs until interrupted (Ctrl+C).
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	err := run(ctx, ":8081")
	stop()

	if err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
}

// run serves Prometheus metrics on addr and simulates API traffic until ctx is done.
func run(ctx context.Context, addr string) error {
	// Local httpbin server (github.com/mccutchen/go-httpbin), so the example runs offline.
	upstream := httptest.NewServer(httpbin.New())
	defer upstream.Close()

	// Create a new REST client with custom settings
	client := &rest.Client{
		BaseURL:        upstream.URL,
		ContentType:    rest.JSON,
		Name:           "httpbin-client",
		ConnectTimeout: time.Duration(2000) * time.Millisecond,
		Timeout:        time.Duration(1000) * time.Millisecond,
		EnableCache:    true,
		EnableTrace:    true,
	}

	listener, err := (&net.ListenConfig{}).Listen(ctx, "tcp", addr)
	if err != nil {
		return fmt.Errorf("listen: %w", err)
	}

	mux := http.NewServeMux()
	mux.Handle("/metrics", promhttp.Handler())
	server := &http.Server{Handler: mux, ReadHeaderTimeout: 5000 * time.Millisecond}

	errCh := make(chan error, 2)
	go func() {
		if serveErr := server.Serve(listener); !errors.Is(serveErr, http.ErrServerClosed) {
			errCh <- serveErr
		}
	}()
	go func() {
		errCh <- simulateTraffic(ctx, client)
	}()

	fmt.Printf("server started, metrics on http://%s/metrics\n", listener.Addr())

	select {
	case <-ctx.Done():
	case err = <-errCh:
	}

	shutdownCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
	defer cancel()

	if shutdownErr := server.Shutdown(shutdownCtx); shutdownErr != nil && err == nil {
		err = fmt.Errorf("shutdown: %w", shutdownErr)
	}

	return err
}

// simulateTraffic sends a request every 10ms until ctx is done.
// It returns the first failed request, or nil when ctx is done.
func simulateTraffic(ctx context.Context, client *rest.Client) error {
	fmt.Println("simulating API requests...")

	ticker := time.NewTicker(10 * time.Millisecond)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return nil
		case <-ticker.C:
		}

		apiURL := fmt.Sprintf("/cache/%d", random(100, 1000))
		response := client.GetWithContext(ctx, apiURL)

		switch {
		case ctx.Err() != nil:
			return nil
		case response.Err != nil:
			return fmt.Errorf("GET %s: %w", apiURL, response.Err)
		case response.StatusCode != http.StatusOK:
			return fmt.Errorf("GET %s: status %d", apiURL, response.StatusCode)
		}

		fmt.Printf("GET %s, Status: %d\n", apiURL, response.StatusCode)
	}
}

func random(minValue, maxValue int64) int64 {
	n, err := rand.Int(rand.Reader, big.NewInt(maxValue-minValue+1))
	if err != nil {
		return minValue
	}

	return n.Int64() + minValue
}
