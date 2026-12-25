// Package fakeapi provides an in-process HTTP server that stands in for the
// public APIs the examples used to call (gorest.co.in, tinyurl.com and a
// static HTML page), so the examples run offline and double as tests.
package fakeapi

import (
	"encoding/json"
	"encoding/xml"
	"net/http"
	"net/http/httptest"
	"time"
)

const (
	// UsersPath is the JSON users collection, shaped like gorest.co.in/public/v2/users.
	UsersPath = "/public/v2/users"
	// UsersXMLPath is the same collection rendered as XML.
	UsersXMLPath = "/public/v2/users.xml"
	// ShortUsersPath redirects to UsersPath, like a URL shortener.
	ShortUsersPath = "/short/users"
	// PagePath is an HTML page served with an ETag, to show response caching.
	PagePath = "/pages/product.html"
	// SlowPath answers after SlowDelay, to force client timeouts.
	SlowPath = "/slow"

	// SlowDelay is how long SlowPath waits before answering.
	SlowDelay = 2 * time.Second

	pageETag = `"product-v1"`
	pageBody = "<!DOCTYPE html><html><head><title>Product</title></head>" +
		"<body><h1>Product</h1></body></html>"
)

// User is a user resource as served by UsersPath and UsersXMLPath.
type User struct {
	XMLName xml.Name `json:"-"      xml:"object"`
	Name    string   `json:"name"   xml:"name"`
	Email   string   `json:"email"  xml:"email"`
	Gender  string   `json:"gender" xml:"gender"`
	Status  string   `json:"status" xml:"status"`
	ID      int      `json:"id"     xml:"id"`
}

// Users is the fixed collection every users endpoint returns.
func Users() []User {
	return []User{
		{ID: 1, Name: "Alice Smith", Email: "alice@example.com", Gender: "female", Status: "active"},
		{ID: 2, Name: "Bob Jones", Email: "bob@example.com", Gender: "male", Status: "inactive"},
		{ID: 3, Name: "Carol White", Email: "carol@example.com", Gender: "female", Status: "active"},
	}
}

// NewServer starts the fake API. Callers must Close it.
func NewServer() *httptest.Server {
	mux := http.NewServeMux()
	mux.HandleFunc("GET "+UsersPath, usersJSON)
	mux.HandleFunc("GET "+UsersXMLPath, usersXML)
	mux.HandleFunc("GET "+ShortUsersPath, func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, UsersPath, http.StatusFound)
	})
	mux.HandleFunc("GET "+PagePath, page)
	mux.HandleFunc("GET "+SlowPath, func(w http.ResponseWriter, r *http.Request) {
		select {
		case <-time.After(SlowDelay):
			w.WriteHeader(http.StatusOK)
		case <-r.Context().Done():
		}
	})

	return httptest.NewServer(mux)
}

func usersJSON(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(Users())
}

func usersXML(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("Content-Type", "application/xml")
	_ = xml.NewEncoder(w).Encode(struct {
		XMLName xml.Name `xml:"objects"`
		List    []User   `xml:"object"`
	}{List: Users()})
}

func page(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("ETag", pageETag)
	w.Header().Set("Cache-Control", "no-cache")

	if r.Header.Get("If-None-Match") == pageETag {
		w.WriteHeader(http.StatusNotModified)

		return
	}

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	_, _ = w.Write([]byte(pageBody))
}
