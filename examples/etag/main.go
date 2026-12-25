package main

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"os"
	"time"

	"github.com/arielsrv/go-restclient/rest"
)

// This example demonstrates ETag-based caching with go-restclient.
//
// Scenario A – 304 Not Modified (content unchanged):
//
//	Request 1 → server returns 200 + ETag "v1" → stored in cache (revalidate=true)
//	Request 2 → client sends If-None-Match: "v1" → server returns 304
//	           → client returns cached response, Cached()=true
//
// Scenario B – 200 after revalidation (content changed):
//
//	Request 1 → server returns 200 + ETag "v1" → stored in cache
//	Request 2 → client sends If-None-Match: "v1" → server returns 200 + ETag "v2"
//	           → cache is force-updated with new response (fix for setNX bug)
//	Request 3 → client sends If-None-Match: "v2" → server returns 304
//	           → client returns updated cached response, Cached()=true
func main() {
	if err := run(); err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
}

func run() error {
	rest.StartMockupServer()
	defer rest.StopMockupServer()

	ctx := context.Background()

	// ── Scenario A: content never changes ──────────────────────────────────────
	fmt.Println("=== Scenario A: content unchanged (304 revalidation) ===")

	const urlA = "http://example.com/resource/a"

	if err := mockVersion(urlA, 1); err != nil {
		return err
	}

	clientA := &rest.Client{EnableCache: true, Timeout: 5 * time.Second}

	a1 := clientA.GetWithContext(ctx, urlA)
	if err := checkResp(a1); err != nil {
		return err
	}
	fmt.Printf("  Request 1 → status=%d  cached=%t  etag=%q  body=%s\n",
		a1.StatusCode, a1.Cached(), a1.Header.Get(rest.ETagHeader), a1.String())

	// Give ristretto time to asynchronously commit the cache entry.
	time.Sleep(15 * time.Millisecond)

	rest.FlushMockups()
	if err := mockNotModified(urlA); err != nil {
		return err
	}

	a2 := clientA.GetWithContext(ctx, urlA)
	if err := checkResp(a2); err != nil {
		return err
	}
	fmt.Printf("  Request 2 → status=%d  cached=%t  etag=%q  body=%s\n",
		a2.StatusCode, a2.Cached(), a2.Header.Get(rest.ETagHeader), a2.String())

	// ── Scenario B: content changes on second request ──────────────────────────
	fmt.Println("=== Scenario B: content changed (cache must be updated) ===")

	rest.FlushMockups()

	const urlB = "http://example.com/resource/b"

	if err := mockVersion(urlB, 1); err != nil {
		return err
	}

	clientB := &rest.Client{EnableCache: true, Timeout: 5 * time.Second}

	b1 := clientB.GetWithContext(ctx, urlB)
	if err := checkResp(b1); err != nil {
		return err
	}
	fmt.Printf("  Request 1 → status=%d  cached=%t  etag=%q  body=%s\n",
		b1.StatusCode, b1.Cached(), b1.Header.Get(rest.ETagHeader), b1.String())

	// Give ristretto time to asynchronously commit the cache entry.
	time.Sleep(15 * time.Millisecond)

	// Simulate content change: server returns 200 with a new ETag
	rest.FlushMockups()
	if err := mockVersion(urlB, 2); err != nil {
		return err
	}

	b2 := clientB.GetWithContext(ctx, urlB)
	if err := checkResp(b2); err != nil {
		return err
	}
	fmt.Printf("  Request 2 → status=%d  cached=%t  etag=%q  body=%s\n",
		b2.StatusCode, b2.Cached(), b2.Header.Get(rest.ETagHeader), b2.String())

	// Give ristretto time to commit the force-updated entry.
	time.Sleep(15 * time.Millisecond)

	// Cache now has "v2". Next revalidation should return 304 and serve updated body.
	rest.FlushMockups()
	if err := mockNotModified(urlB); err != nil {
		return err
	}

	b3 := clientB.GetWithContext(ctx, urlB)
	if err := checkResp(b3); err != nil {
		return err
	}
	fmt.Printf("  Request 3 → status=%d  cached=%t  etag=%q  body=%s\n",
		b3.StatusCode, b3.Cached(), b3.Header.Get(rest.ETagHeader), b3.String())

	if b3.String() != `{"version":2}` {
		return errors.New("FAIL: cache was NOT updated after content change (stale body returned)")
	}
	fmt.Println("  OK: cache correctly updated after content change.")

	return nil
}

// mockVersion registers a 200 response for url whose body and ETag carry the given version.
func mockVersion(url string, version int) error {
	err := rest.AddMockups(&rest.Mock{
		URL:          url,
		HTTPMethod:   http.MethodGet,
		RespHTTPCode: http.StatusOK,
		RespBody:     fmt.Sprintf(`{"version":%d}`, version),
		RespHeaders: http.Header{
			"Etag":                          {fmt.Sprintf("v%d", version)},
			rest.CanonicalContentTypeHeader: {"application/json"},
		},
	})
	if err != nil {
		return fmt.Errorf("setup error: %w", err)
	}

	return nil
}

// mockNotModified registers a 304 Not Modified response for url.
func mockNotModified(url string) error {
	err := rest.AddMockups(&rest.Mock{
		URL:          url,
		HTTPMethod:   http.MethodGet,
		RespHTTPCode: http.StatusNotModified,
	})
	if err != nil {
		return fmt.Errorf("setup error: %w", err)
	}

	return nil
}

func checkResp(r *rest.Response) error {
	if r == nil {
		return errors.New("request error: nil response")
	}

	if r.Err != nil {
		return fmt.Errorf("request error: %w", r.Err)
	}

	return nil
}
