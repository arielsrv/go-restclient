package main

import (
	"context"
	"fmt"
	"iter"
	"net/http"
	"os"
	"slices"
	"time"

	"github.com/arielsrv/go-restclient/examples/internal/fakeapi"
	"github.com/arielsrv/go-restclient/rest"
)

type UserResponse struct {
	Name   string `json:"name"`
	Email  string `json:"email"`
	Gender string `json:"gender"`
	Status string `json:"status"`
	ID     int    `json:"id"`
}

type UsersClient struct {
	httpClient rest.HTTPClient
}

func NewUsersClient(httpClient rest.HTTPClient) *UsersClient {
	return &UsersClient{
		httpClient: httpClient,
	}
}

func (r *UsersClient) GetUsers(ctx context.Context) (iter.Seq[UserResponse], error) {
	response := r.httpClient.GetWithContext(ctx, "/public/v2/users")
	if response.Err != nil {
		return nil, response.Err
	}

	if response.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("status code: %d", response.StatusCode)
	}

	var usersResponse []UserResponse
	err := response.FillUp(&usersResponse)
	if err != nil {
		return nil, err
	}

	return slices.Values(usersResponse), nil
}

type UserDTO struct {
	Name   string `json:"name"`
	Email  string `json:"email"`
	Gender string `json:"gender"`
	Status string `json:"status"`
	ID     int    `json:"id"`
}

type UsersService struct {
	usersClient *UsersClient
}

func NewUsersService(usersClient *UsersClient) *UsersService {
	return &UsersService{usersClient: usersClient}
}

func (r *UsersService) GetUsers(ctx context.Context) (iter.Seq[UserDTO], error) {
	usersResponse, err := r.usersClient.GetUsers(ctx)
	if err != nil {
		return nil, err
	}

	return func(yield func(userDTO UserDTO) bool) {
		for userResponse := range usersResponse {
			yield(UserDTO(userResponse))
		}
	}, nil
}

func main() {
	if err := run(); err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
}

func run() error {
	ctx := context.Background()

	// Local stand-in for the public API (see examples/internal/fakeapi), so the example runs offline.
	server := fakeapi.NewServer()
	defer server.Close()

	usersService := NewUsersService(
		NewUsersClient(&rest.Client{
			Name:        "fake-api",                             // required for logging and tracing
			BaseURL:     server.URL,                             // optional parameters
			ContentType: rest.JSON,                              // rest.JSON by default (rest.XML, rest.FORM, etc.)
			Timeout:     time.Millisecond * time.Duration(2000), // transmission timeout
		}),
	)

	users, err := usersService.GetUsers(ctx)
	if err != nil {
		return fmt.Errorf("error: %w", err)
	}

	// Print the users, lazy loading
	for user := range users {
		fmt.Printf("User: %d, Name: %s, Email: %s\n", user.ID, user.Name, user.Email)
	}

	return nil
}
