package main

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/arielsrv/go-restclient/rest"
)

const baseURL = "https://api.example.com"

func main() {
	if err := run(); err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
}

func run() error {
	fmt.Println("=== Go RESTClient Mock Server Examples ===")

	examples := []struct {
		run   func() error
		title string
	}{
		{title: "1. Basic Mock Setup:", run: basicMockExample},
		{title: "2. Mock with Headers:", run: mockWithHeadersExample},
		{title: "3. Multiple HTTP Methods:", run: multipleMethodsExample},
		{title: "4. Error Scenarios:", run: errorScenariosExample},
	}

	for i, example := range examples {
		if i > 0 {
			fmt.Println("\n" + strings.Repeat("=", 50) + "\n")
		}

		fmt.Println(example.title)

		if err := example.run(); err != nil {
			return fmt.Errorf("%s %w", example.title, err)
		}
	}

	return nil
}

// expectStatus returns an error if response failed or has an unexpected status code.
func expectStatus(response *rest.Response, want int) error {
	if response.Err != nil {
		return fmt.Errorf("request error: %w", response.Err)
	}

	if response.StatusCode != want {
		return fmt.Errorf("status %d, want %d", response.StatusCode, want)
	}

	return nil
}

func basicMockExample() error {
	// Start the mock server
	rest.StartMockupServer()
	defer rest.StopMockupServer()

	// Define mock responses
	userMock := &rest.Mock{
		URL:          baseURL + "/users",
		HTTPMethod:   http.MethodGet,
		RespHTTPCode: http.StatusOK,
		RespBody:     `[{"id":1,"name":"John Doe","email":"john@example.com"}]`,
		RespHeaders: http.Header{
			"Content-Type":  {"application/json"},
			"Cache-Control": {"max-age=3600"},
		},
	}

	// Add mock to the server
	if err := rest.AddMockups(userMock); err != nil {
		return fmt.Errorf("error adding mock: %w", err)
	}

	// Create client and make request
	client := &rest.Client{
		Name:        "test-client",
		BaseURL:     baseURL,
		ContentType: rest.JSON,
		Timeout:     5 * time.Second,
	}

	response := client.GetWithContext(context.Background(), "/users")
	if err := expectStatus(response, http.StatusOK); err != nil {
		return err
	}

	fmt.Printf("Status: %d\n", response.StatusCode)
	fmt.Printf("Body: %s\n", response.String())
	fmt.Printf("Cache-Control: %s\n", response.Header.Get("Cache-Control"))

	return nil
}

func mockWithHeadersExample() error {
	rest.StartMockupServer()
	defer rest.StopMockupServer()

	// Mock that validates request headers
	authMock := &rest.Mock{
		URL:        baseURL + "/protected",
		HTTPMethod: http.MethodGet,
		ReqHeaders: http.Header{
			"Authorization": {"Bearer valid-token"},
			"X-API-Key":     {"test-key"},
		},
		RespHTTPCode: http.StatusOK,
		RespBody:     `{"message":"Access granted"}`,
	}

	if err := rest.AddMockups(authMock); err != nil {
		return fmt.Errorf("error adding mock: %w", err)
	}

	client := &rest.Client{
		Name:        "auth-client",
		BaseURL:     baseURL,
		ContentType: rest.JSON,
	}

	// Add required headers
	headers := make(http.Header)
	headers.Set("Authorization", "Bearer valid-token")
	headers.Set("X-Api-Key", "test-key")

	response := client.GetWithContext(context.Background(), "/protected", headers)
	if err := expectStatus(response, http.StatusOK); err != nil {
		return err
	}

	fmt.Printf("Response: %s\n", response.String())

	return nil
}

func multipleMethodsExample() error {
	rest.StartMockupServer()
	defer rest.StopMockupServer()

	// GET mock
	getMock := &rest.Mock{
		URL:          baseURL + "/users/1",
		HTTPMethod:   http.MethodGet,
		RespHTTPCode: http.StatusOK,
		RespBody:     `{"id":1,"name":"John Doe"}`,
	}

	// POST mock
	postMock := &rest.Mock{
		URL:          baseURL + "/users",
		HTTPMethod:   http.MethodPost,
		ReqBody:      `{"name":"Jane Doe","email":"jane@example.com"}`,
		RespHTTPCode: http.StatusCreated,
		RespBody:     `{"id":2,"name":"Jane Doe","email":"jane@example.com"}`,
	}

	// PUT mock
	putMock := &rest.Mock{
		URL:          baseURL + "/users/1",
		HTTPMethod:   http.MethodPut,
		ReqBody:      `{"name":"John Updated"}`,
		RespHTTPCode: http.StatusOK,
		RespBody:     `{"id":1,"name":"John Updated"}`,
	}

	// DELETE mock
	deleteMock := &rest.Mock{
		URL:          baseURL + "/users/1",
		HTTPMethod:   http.MethodDelete,
		RespHTTPCode: http.StatusNoContent,
		RespBody:     "",
	}

	if err := rest.AddMockups(getMock, postMock, putMock, deleteMock); err != nil {
		return fmt.Errorf("error adding mock: %w", err)
	}

	client := &rest.Client{
		Name:        "crud-client",
		BaseURL:     baseURL,
		ContentType: rest.JSON,
	}

	// Test GET
	response := client.Get("/users/1")
	if err := expectStatus(response, http.StatusOK); err != nil {
		return fmt.Errorf("GET: %w", err)
	}
	fmt.Printf("GET Response: %s\n", response.String())

	// Test POST
	userData := map[string]string{
		"name":  "Jane Doe",
		"email": "jane@example.com",
	}
	response = client.Post("/users", userData)
	if err := expectStatus(response, http.StatusCreated); err != nil {
		return fmt.Errorf("POST: %w", err)
	}
	fmt.Printf("POST Response: %s\n", response.String())

	// Test PUT
	updateData := map[string]string{"name": "John Updated"}
	response = client.Put("/users/1", updateData)
	if err := expectStatus(response, http.StatusOK); err != nil {
		return fmt.Errorf("PUT: %w", err)
	}
	fmt.Printf("PUT Response: %s\n", response.String())

	// Test DELETE
	response = client.Delete("/users/1")
	if err := expectStatus(response, http.StatusNoContent); err != nil {
		return fmt.Errorf("DELETE: %w", err)
	}
	fmt.Printf("DELETE Status: %d\n", response.StatusCode)

	return nil
}

func errorScenariosExample() error {
	rest.StartMockupServer()
	defer rest.StopMockupServer()

	// 404 Not Found mock
	notFoundMock := &rest.Mock{
		URL:          baseURL + "/users/999",
		HTTPMethod:   http.MethodGet,
		RespHTTPCode: http.StatusNotFound,
		RespBody:     `{"error":"User not found"}`,
	}

	// 500 Internal Server Error mock
	serverErrorMock := &rest.Mock{
		URL:          baseURL + "/error",
		HTTPMethod:   http.MethodGet,
		RespHTTPCode: http.StatusInternalServerError,
		RespBody:     `{"error":"Internal server error"}`,
	}

	// Timeout mock: a Mock with Timeout never answers, so the request fails with a transport error.
	timeoutMock := &rest.Mock{
		URL:          baseURL + "/slow",
		HTTPMethod:   http.MethodGet,
		RespHTTPCode: http.StatusOK,
		RespBody:     `{"message":"Slow response"}`,
		Timeout:      3 * time.Second, // Slower than the client timeout
	}

	if err := rest.AddMockups(notFoundMock, serverErrorMock, timeoutMock); err != nil {
		return fmt.Errorf("error adding mock: %w", err)
	}

	client := &rest.Client{
		Name:        "error-test-client",
		BaseURL:     baseURL,
		ContentType: rest.JSON,
		Timeout:     1 * time.Second, // Client timeout
	}

	// Test 404
	response := client.Get("/users/999")
	if err := expectStatus(response, http.StatusNotFound); err != nil {
		return fmt.Errorf("404: %w", err)
	}
	fmt.Printf("404 Status: %d, Body: %s\n", response.StatusCode, response.String())

	// Test 500
	response = client.Get("/error")
	if err := expectStatus(response, http.StatusInternalServerError); err != nil {
		return fmt.Errorf("500: %w", err)
	}
	fmt.Printf("500 Status: %d, Body: %s\n", response.StatusCode, response.String())

	// Test timeout
	response = client.Get("/slow")
	if response.Err == nil {
		return errors.New("timeout: expected an error, got none")
	}
	fmt.Printf("Timeout Error: %v\n", response.Err)

	return nil
}
