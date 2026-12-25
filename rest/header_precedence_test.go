package rest_test

import (
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/arielsrv/go-restclient/rest"
)

// headerRecorder is a test server that records the headers of the last request it received.
type headerRecorder struct {
	*httptest.Server

	last http.Header
	mu   sync.Mutex
}

func newHeaderRecorder(t *testing.T) *headerRecorder {
	t.Helper()

	rec := &headerRecorder{}
	rec.Server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		rec.mu.Lock()
		rec.last = r.Header.Clone()
		rec.mu.Unlock()
		w.WriteHeader(http.StatusOK)
	}))
	t.Cleanup(rec.Close)

	return rec
}

func (r *headerRecorder) lastHeader() http.Header {
	r.mu.Lock()
	defer r.mu.Unlock()

	return r.last
}

func TestHeaders_PerCallOverridesDefaultAndGzip(t *testing.T) {
	rec := newHeaderRecorder(t)
	client := &rest.Client{
		BaseURL:        rec.URL,
		EnableGzip:     true,
		DefaultHeaders: http.Header{"Accept-Encoding": {"gzip"}},
	}

	headers := make(http.Header)
	headers.Set("Accept-Encoding", "identity")

	response := client.Get("/", headers)
	require.NoError(t, response.Err)
	assert.Equal(t, []string{"identity"}, rec.lastHeader().Values("Accept-Encoding"))
}

func TestHeaders_SameValueFromEveryLayerIsSentOnce(t *testing.T) {
	rec := newHeaderRecorder(t)
	client := &rest.Client{
		BaseURL:        rec.URL,
		EnableGzip:     true,
		DefaultHeaders: http.Header{"Accept-Encoding": {"gzip"}},
	}

	headers := make(http.Header)
	headers.Set("Accept-Encoding", "gzip")

	response := client.Get("/", headers)
	require.NoError(t, response.Err)
	assert.Equal(t, []string{"gzip"}, rec.lastHeader().Values("Accept-Encoding"))
}

func TestHeaders_DefaultOverridesGzip(t *testing.T) {
	rec := newHeaderRecorder(t)
	client := &rest.Client{
		BaseURL:        rec.URL,
		EnableGzip:     true,
		DefaultHeaders: http.Header{"Accept-Encoding": {"br"}},
	}

	response := client.Get("/")
	require.NoError(t, response.Err)
	assert.Equal(t, []string{"br"}, rec.lastHeader().Values("Accept-Encoding"))
}

func TestHeaders_PerCallOverridesDefault(t *testing.T) {
	rec := newHeaderRecorder(t)
	client := &rest.Client{
		BaseURL:        rec.URL,
		DefaultHeaders: http.Header{"Authorization": {"Bearer default"}},
	}

	headers := make(http.Header)
	headers.Set("Authorization", "Bearer per-call")

	response := client.Get("/", headers)
	require.NoError(t, response.Err)
	assert.Equal(t, []string{"Bearer per-call"}, rec.lastHeader().Values("Authorization"))

	// The next request without a per-call header falls back to the default again.
	response = client.Get("/")
	require.NoError(t, response.Err)
	assert.Equal(t, []string{"Bearer default"}, rec.lastHeader().Values("Authorization"))
}

func TestHeaders_PerCallOverridesContentType(t *testing.T) {
	rec := newHeaderRecorder(t)
	client := &rest.Client{BaseURL: rec.URL, ContentType: rest.JSON}

	headers := make(http.Header)
	headers.Set("Content-Type", "application/merge-patch+json")

	response := client.Patch("/", map[string]string{"a": "b"}, headers)
	require.NoError(t, response.Err)
	assert.Equal(t, []string{"application/merge-patch+json"}, rec.lastHeader().Values("Content-Type"))
}

func TestHeaders_MultipleValuesWithinALayerAreKept(t *testing.T) {
	rec := newHeaderRecorder(t)
	client := &rest.Client{
		BaseURL:        rec.URL,
		DefaultHeaders: http.Header{"X-Default": {"d1", "d2"}},
	}

	headers := make(http.Header)
	headers.Add("X-Per-Call", "v1")
	headers.Add("X-Per-Call", "v2")

	response := client.Get("/", headers)
	require.NoError(t, response.Err)
	assert.Equal(t, []string{"d1", "d2"}, rec.lastHeader().Values("X-Default"))
	assert.Equal(t, []string{"v1", "v2"}, rec.lastHeader().Values("X-Per-Call"))
}

func TestHeaders_NonCanonicalDefaultKeyIsCanonicalized(t *testing.T) {
	rec := newHeaderRecorder(t)
	client := &rest.Client{
		BaseURL:        rec.URL,
		EnableGzip:     true,
		DefaultHeaders: http.Header{"accept-encoding": {"br"}},
	}

	headers := http.Header{"x-per-call": {"v1"}}

	response := client.Get("/", headers)
	require.NoError(t, response.Err)
	assert.Equal(t, []string{"br"}, rec.lastHeader().Values("Accept-Encoding"))
	assert.Equal(t, []string{"v1"}, rec.lastHeader().Values("X-Per-Call"))
}

func TestHeaders_DefaultHeadersAreNotMutated(t *testing.T) {
	rec := newHeaderRecorder(t)
	defaults := http.Header{"X-Default": {"d1"}}
	client := &rest.Client{BaseURL: rec.URL, DefaultHeaders: defaults}

	for range 3 {
		response := client.Get("/")
		require.NoError(t, response.Err)
		assert.Equal(t, []string{"d1"}, rec.lastHeader().Values("X-Default"))
	}

	assert.Equal(t, http.Header{"X-Default": {"d1"}}, defaults)
}

func TestHeaders_SeveralPerCallMapsAreOneLayer(t *testing.T) {
	rec := newHeaderRecorder(t)
	client := &rest.Client{
		BaseURL:        rec.URL,
		DefaultHeaders: http.Header{"X-Tag": {"default"}},
	}

	response := client.Get("/", http.Header{"X-Tag": {"a"}}, http.Header{"X-Tag": {"b"}})
	require.NoError(t, response.Err)
	assert.Equal(t, []string{"a", "b"}, rec.lastHeader().Values("X-Tag"))
}

func TestHeaders_EmptyPerCallValueKeepsDefault(t *testing.T) {
	rec := newHeaderRecorder(t)
	client := &rest.Client{
		BaseURL:        rec.URL,
		DefaultHeaders: http.Header{"X-Tag": {"default"}},
	}

	// A per-call key without values doesn't clear the default.
	response := client.Get("/", http.Header{"X-Tag": {}})
	require.NoError(t, response.Err)
	assert.Equal(t, []string{"default"}, rec.lastHeader().Values("X-Tag"))
}
