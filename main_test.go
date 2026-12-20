package main

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"reflect"
	"strings"
	"testing"

	"github.com/mark3labs/mcp-go/mcp"
)

// Mock server that simulates Audiobookshelf API
func setupMockABSServer() *httptest.Server {
	mux := http.NewServeMux()

	// Server endpoints
	mux.HandleFunc("/ping", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(map[string]string{"success": "true"})
	})

	mux.HandleFunc("/healthcheck", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(map[string]bool{"healthy": true})
	})

	mux.HandleFunc("/status", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(map[string]interface{}{
			"isInit":   true,
			"language": "en-us",
		})
	})

	// Libraries endpoints
	mux.HandleFunc("/api/libraries", func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodPost {
			// Handle POST - create library
			var payload map[string]interface{}
			if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
				http.Error(w, "Invalid JSON", http.StatusBadRequest)
				return
			}

			// Validate required fields
			if _, ok := payload["name"]; !ok {
				http.Error(w, "name is required", http.StatusBadRequest)
				return
			}
			if _, ok := payload["folders"]; !ok {
				http.Error(w, "folders is required", http.StatusBadRequest)
				return
			}

			w.WriteHeader(http.StatusOK)
			json.NewEncoder(w).Encode(map[string]interface{}{
				"id":      "new-lib-123",
				"name":    payload["name"],
				"folders": payload["folders"],
			})
			return
		}

		// Handle GET - list libraries
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(map[string]interface{}{
			"libraries": []map[string]string{
				{"id": "lib1", "name": "Audiobooks"},
				{"id": "lib2", "name": "Podcasts"},
			},
		})
	})

	mux.HandleFunc("/api/libraries/", func(w http.ResponseWriter, r *http.Request) {
		parts := strings.Split(strings.TrimPrefix(r.URL.Path, "/api/libraries/"), "/")
		if len(parts) == 0 || parts[0] == "" {
			http.Error(w, "Library ID required", http.StatusBadRequest)
			return
		}

		libraryID := parts[0]

		if len(parts) == 1 {
			// Base library info
			w.WriteHeader(http.StatusOK)
			json.NewEncoder(w).Encode(map[string]interface{}{
				"id":   libraryID,
				"name": "Test Library",
			})
			return
		}

		// Sub-resources
		subResource := parts[1]
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(map[string]interface{}{
			"libraryId": libraryID,
			"resource":  subResource,
			"data":      []interface{}{},
		})
	})

	// Items endpoints
	mux.HandleFunc("/api/items/", func(w http.ResponseWriter, r *http.Request) {
		itemID := strings.TrimPrefix(r.URL.Path, "/api/items/")
		parts := strings.Split(itemID, "/")

		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(map[string]interface{}{
			"id":   parts[0],
			"type": "book",
		})
	})

	// Authors endpoints
	mux.HandleFunc("/api/authors/", func(w http.ResponseWriter, r *http.Request) {
		path := strings.TrimPrefix(r.URL.Path, "/api/authors/")
		parts := strings.Split(path, "/")

		if len(parts) > 1 && parts[1] == "image" {
			w.WriteHeader(http.StatusOK)
			w.Write([]byte("fake-image-data"))
			return
		}

		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(map[string]interface{}{
			"id":   parts[0],
			"name": "Test Author",
		})
	})

	// Series endpoints
	mux.HandleFunc("/api/series/", func(w http.ResponseWriter, r *http.Request) {
		seriesID := strings.TrimPrefix(r.URL.Path, "/api/series/")
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(map[string]interface{}{
			"id":   seriesID,
			"name": "Test Series",
		})
	})

	// Users endpoints
	mux.HandleFunc("/api/users", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(map[string]interface{}{
			"users": []map[string]string{
				{"id": "user1", "username": "admin"},
			},
		})
	})

	mux.HandleFunc("/api/users/online", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(map[string]interface{}{
			"users": []map[string]string{},
		})
	})

	mux.HandleFunc("/api/users/", func(w http.ResponseWriter, r *http.Request) {
		path := strings.TrimPrefix(r.URL.Path, "/api/users/")
		parts := strings.Split(path, "/")

		if len(parts) == 1 {
			w.WriteHeader(http.StatusOK)
			json.NewEncoder(w).Encode(map[string]interface{}{
				"id":       parts[0],
				"username": "testuser",
			})
			return
		}

		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(map[string]interface{}{
			"userId":   parts[0],
			"resource": parts[1],
		})
	})

	// Me endpoints
	mux.HandleFunc("/api/me", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(map[string]interface{}{
			"id":       "current-user",
			"username": "me",
		})
	})

	mux.HandleFunc("/api/me/listening-sessions", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(map[string]interface{}{
			"sessions": []interface{}{},
		})
	})

	mux.HandleFunc("/api/me/listening-stats", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(map[string]interface{}{
			"totalTime": 0,
		})
	})

	mux.HandleFunc("/api/me/items-in-progress", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(map[string]interface{}{
			"items": []interface{}{},
		})
	})

	mux.HandleFunc("/api/me/progress/", func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodPatch {
			var body map[string]interface{}
			json.NewDecoder(r.Body).Decode(&body)
			json.NewEncoder(w).Encode(map[string]interface{}{"path": r.URL.Path, "body": body})
			return
		}
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(map[string]interface{}{
			"progress": 0.5,
		})
	})

	// Sessions endpoints
	mux.HandleFunc("/api/sessions", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(map[string]interface{}{
			"sessions": []interface{}{},
		})
	})

	mux.HandleFunc("/api/sessions/", func(w http.ResponseWriter, r *http.Request) {
		sessionID := strings.TrimPrefix(r.URL.Path, "/api/sessions/")
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(map[string]interface{}{
			"id": sessionID,
		})
	})

	// Podcasts endpoints
	mux.HandleFunc("/api/podcasts", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(map[string]interface{}{
			"podcasts": []interface{}{},
		})
	})

	mux.HandleFunc("/api/podcasts/", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(map[string]interface{}{
			"id": "podcast1",
		})
	})

	// Collections endpoints
	mux.HandleFunc("/api/collections", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(map[string]interface{}{
			"collections": []interface{}{},
		})
	})

	mux.HandleFunc("/api/collections/", func(w http.ResponseWriter, r *http.Request) {
		collectionID := strings.TrimPrefix(r.URL.Path, "/api/collections/")
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(map[string]interface{}{
			"id": collectionID,
		})
	})

	// Playlists endpoints
	mux.HandleFunc("/api/playlists", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(map[string]interface{}{
			"playlists": []interface{}{},
		})
	})

	mux.HandleFunc("/api/playlists/", func(w http.ResponseWriter, r *http.Request) {
		playlistID := strings.TrimPrefix(r.URL.Path, "/api/playlists/")
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(map[string]interface{}{
			"id": playlistID,
		})
	})

	// Backups endpoint
	mux.HandleFunc("/api/backups", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(map[string]interface{}{
			"backups": []interface{}{},
		})
	})

	// Filesystem endpoint
	mux.HandleFunc("/api/filesystem", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(map[string]interface{}{
			"directories": []string{"/audiobooks", "/podcasts"},
		})
	})

	// Authorize endpoint
	mux.HandleFunc("/api/authorize", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(map[string]interface{}{
			"user":   map[string]string{"id": "user1"},
			"server": map[string]string{"version": "2.0.0"},
		})
	})

	// Tags endpoint
	mux.HandleFunc("/api/tags", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(map[string]interface{}{
			"tags": []string{"fiction", "non-fiction"},
		})
	})

	// Genres endpoint
	mux.HandleFunc("/api/genres", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(map[string]interface{}{
			"genres": []string{"Fantasy", "Science Fiction", "Mystery"},
		})
	})

	// Library search endpoint (echoes q) and podcast episode delete endpoint (echoes hard)
	mux.HandleFunc("/api/libraries/lib1/search", func(w http.ResponseWriter, r *http.Request) {
		json.NewEncoder(w).Encode(map[string]interface{}{"q": r.URL.Query().Get("q")})
	})
	mux.HandleFunc("/api/podcasts/pod1/episode/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/podcasts/pod1/episode/ep1" {
			w.WriteHeader(http.StatusNotFound)
			return
		}
		if r.Method != http.MethodDelete {
			w.WriteHeader(http.StatusMethodNotAllowed)
			return
		}
		json.NewEncoder(w).Encode(map[string]string{"deleted": "ep1", "hard": r.URL.Query().Get("hard")})
	})

	return httptest.NewServer(mux)
}

// Helper to create a basic request with auth
func makeRequest(params map[string]interface{}) mcp.CallToolRequest {
	return mcp.CallToolRequest{
		Params: mcp.CallToolParams{
			Name:      "",
			Arguments: params,
		},
	}
}

func TestGetEnvOrParam(t *testing.T) {
	tests := []struct {
		name       string
		paramValue string
		envKey     string
		envValue   string
		expected   string
	}{
		{
			name:       "prefer param over env",
			paramValue: "param_value",
			envKey:     "TEST_KEY",
			envValue:   "env_value",
			expected:   "param_value",
		},
		{
			name:       "use env when param empty",
			paramValue: "",
			envKey:     "TEST_KEY",
			envValue:   "env_value",
			expected:   "env_value",
		},
		{
			name:       "return empty when both empty",
			paramValue: "",
			envKey:     "TEST_KEY",
			envValue:   "",
			expected:   "",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.envValue != "" {
				os.Setenv(tt.envKey, tt.envValue)
				defer os.Unsetenv(tt.envKey)
			}

			result := getEnvOrParam(tt.paramValue, tt.envKey)
			if result != tt.expected {
				t.Errorf("expected %q, got %q", tt.expected, result)
			}
		})
	}
}

func TestGetABSConfig(t *testing.T) {
	tests := []struct {
		name        string
		params      map[string]interface{}
		envBaseURL  string
		envToken    string
		expectError bool
		expectedURL string
	}{
		{
			name: "valid params",
			params: map[string]interface{}{
				"base_url": "https://abs.example.com",
				"token":    "test-token",
			},
			expectError: false,
			expectedURL: "https://abs.example.com/api",
		},
		{
			name:        "use env vars",
			params:      map[string]interface{}{},
			envBaseURL:  "https://env.example.com",
			envToken:    "env-token",
			expectError: false,
			expectedURL: "https://env.example.com/api",
		},
		{
			name: "missing base_url",
			params: map[string]interface{}{
				"token": "test-token",
			},
			expectError: true,
		},
		{
			name: "missing token",
			params: map[string]interface{}{
				"base_url": "https://abs.example.com",
			},
			expectError: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.envBaseURL != "" {
				os.Setenv("ABS_BASE_URL", tt.envBaseURL)
				defer os.Unsetenv("ABS_BASE_URL")
			}
			if tt.envToken != "" {
				os.Setenv("ABS_API_KEY", tt.envToken)
				defer os.Unsetenv("ABS_API_KEY")
			}

			request := makeRequest(tt.params)
			baseURL, token, err := getABSConfig(request)

			if tt.expectError {
				if err == nil {
					t.Error("expected error, got nil")
				}
			} else {
				if err != nil {
					t.Errorf("unexpected error: %v", err)
				}
				if baseURL != tt.expectedURL {
					t.Errorf("expected URL %q, got %q", tt.expectedURL, baseURL)
				}
				if token == "" {
					t.Error("expected non-empty token")
				}
			}
		})
	}
}

func TestABSGET(t *testing.T) {
	mockServer := setupMockABSServer()
	defer mockServer.Close()

	tests := []struct {
		name        string
		path        string
		expectError bool
		checkBody   func([]byte) error
	}{
		{
			name:        "successful GET request",
			path:        "/ping",
			expectError: false,
			checkBody: func(body []byte) error {
				if !strings.Contains(string(body), "success") {
					return fmt.Errorf("expected 'success' in body, got: %s", string(body))
				}
				return nil
			},
		},
		{
			name:        "libraries endpoint",
			path:        "/api/libraries",
			expectError: false,
			checkBody: func(body []byte) error {
				if !strings.Contains(string(body), "libraries") {
					return fmt.Errorf("expected 'libraries' in body, got: %s", string(body))
				}
				return nil
			},
		},
		{
			name:        "404 endpoint",
			path:        "/api/nonexistent",
			expectError: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			body, err := absGET(context.Background(), mockServer.URL, "test-token", tt.path)

			if tt.expectError {
				if err == nil {
					t.Error("expected error, got nil")
				}
			} else {
				if err != nil {
					t.Errorf("unexpected error: %v", err)
				}
				if tt.checkBody != nil {
					if err := tt.checkBody(body); err != nil {
						t.Error(err)
					}
				}
			}
		})
	}
}

func TestEndpointHandlers(t *testing.T) {
	mockServer := setupMockABSServer()
	defer mockServer.Close()

	// Remove /api from mock server URL since getABSConfig adds it
	baseURL := strings.TrimSuffix(mockServer.URL, "/api")

	tests := []struct {
		name        string
		handler     func(context.Context, mcp.CallToolRequest) (*mcp.CallToolResult, error)
		params      map[string]interface{}
		expectError bool
		checkResult func(*mcp.CallToolResult) error
	}{
		{
			name:    "libraries handler",
			handler: createSimpleGETHandler("/libraries"),
			params: map[string]interface{}{
				"base_url": baseURL,
				"token":    "test-token",
			},
			expectError: false,
			checkResult: func(result *mcp.CallToolResult) error {
				if len(result.Content) == 0 {
					return fmt.Errorf("expected content, got empty")
				}
				return nil
			},
		},
		{
			name:    "library by ID handler",
			handler: createGETByIDHandler("/libraries/%s", "library_id"),
			params: map[string]interface{}{
				"base_url":   baseURL,
				"token":      "test-token",
				"library_id": "lib123",
			},
			expectError: false,
			checkResult: func(result *mcp.CallToolResult) error {
				if len(result.Content) == 0 {
					return fmt.Errorf("expected content, got empty")
				}
				return nil
			},
		},
		{
			name:    "author handler",
			handler: createGETByIDHandler("/authors/%s", "author_id"),
			params: map[string]interface{}{
				"base_url":  baseURL,
				"token":     "test-token",
				"author_id": "author123",
			},
			expectError: false,
		},
		{
			name:    "series handler",
			handler: createGETByIDHandler("/series/%s", "series_id"),
			params: map[string]interface{}{
				"base_url":  baseURL,
				"token":     "test-token",
				"series_id": "series123",
			},
			expectError: false,
		},
		{
			name:    "users handler",
			handler: createSimpleGETHandler("/users"),
			params: map[string]interface{}{
				"base_url": baseURL,
				"token":    "test-token",
			},
			expectError: false,
		},
		{
			name:    "tags handler",
			handler: createSimpleGETHandler("/tags"),
			params: map[string]interface{}{
				"base_url": baseURL,
				"token":    "test-token",
			},
			expectError: false,
		},
		{
			name:    "genres handler",
			handler: createSimpleGETHandler("/genres"),
			params: map[string]interface{}{
				"base_url": baseURL,
				"token":    "test-token",
			},
			expectError: false,
		},
		{
			name:    "missing required ID parameter",
			handler: createGETByIDHandler("/libraries/%s", "library_id"),
			params: map[string]interface{}{
				"base_url": baseURL,
				"token":    "test-token",
			},
			expectError: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			request := makeRequest(tt.params)
			result, err := tt.handler(context.Background(), request)

			if tt.expectError {
				if err != nil || (result != nil && result.IsError) {
					// Expected error
					return
				}
				t.Error("expected error, got success")
			} else {
				if err != nil {
					t.Errorf("unexpected error: %v", err)
				}
				if result == nil {
					t.Error("expected result, got nil")
				}
				if result.IsError {
					t.Errorf("result returned error: %v", result)
				}
				if tt.checkResult != nil {
					if err := tt.checkResult(result); err != nil {
						t.Error(err)
					}
				}
			}
		})
	}
}

func TestSubResourceHandlers(t *testing.T) {
	mockServer := setupMockABSServer()
	defer mockServer.Close()

	baseURL := strings.TrimSuffix(mockServer.URL, "/api")

	tests := []struct {
		name           string
		basePath       string
		idParamName    string
		subResources   []string
		params         map[string]interface{}
		expectedInPath string
	}{
		{
			name:         "library with items sub-resource",
			basePath:     "/libraries/%s",
			idParamName:  "library_id",
			subResources: []string{"items", "authors", "series"},
			params: map[string]interface{}{
				"base_url":   baseURL,
				"token":      "test-token",
				"library_id": "lib123",
				"items":      true,
			},
			expectedInPath: "items",
		},
		{
			name:         "library without sub-resource",
			basePath:     "/libraries/%s",
			idParamName:  "library_id",
			subResources: []string{"items", "authors"},
			params: map[string]interface{}{
				"base_url":   baseURL,
				"token":      "test-token",
				"library_id": "lib123",
			},
			expectedInPath: "lib123",
		},
		{
			name:         "user with listening-sessions",
			basePath:     "/users/%s",
			idParamName:  "user_id",
			subResources: []string{"listening-sessions", "listening-stats"},
			params: map[string]interface{}{
				"base_url":           baseURL,
				"token":              "test-token",
				"user_id":            "user123",
				"listening-sessions": true,
			},
			expectedInPath: "listening-sessions",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			handler := createGETByIDWithSubResourceHandler(tt.basePath, tt.idParamName, tt.subResources)
			request := makeRequest(tt.params)
			result, err := handler(context.Background(), request)

			if err != nil {
				t.Errorf("unexpected error: %v", err)
			}
			if result == nil {
				t.Error("expected result, got nil")
			}
			if result.IsError {
				t.Errorf("result returned error: %v", result)
			}

			// Check that result contains expected data
			if len(result.Content) == 0 {
				t.Error("expected content, got empty")
			}
		})
	}
}

func TestAuthorizationHeader(t *testing.T) {
	// Create a test server that checks the Authorization header
	called := false
	var receivedAuth string

	testServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		called = true
		receivedAuth = r.Header.Get("Authorization")
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(map[string]string{"status": "ok"})
	}))
	defer testServer.Close()

	expectedToken := "test-bearer-token"
	_, err := absGET(context.Background(), testServer.URL, expectedToken, "/test")

	if err != nil {
		t.Errorf("unexpected error: %v", err)
	}
	if !called {
		t.Error("test server was not called")
	}

	expectedAuth := "Bearer " + expectedToken
	if receivedAuth != expectedAuth {
		t.Errorf("expected Authorization header %q, got %q", expectedAuth, receivedAuth)
	}
}

func TestContextCancellation(t *testing.T) {
	// Create a server that delays response
	testServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		<-r.Context().Done()
	}))
	defer testServer.Close()

	ctx, cancel := context.WithCancel(context.Background())
	cancel() // Cancel immediately

	_, err := absGET(ctx, testServer.URL, "token", "/test")
	if err == nil {
		t.Error("expected error from cancelled context, got nil")
	}
}

func TestABSPOST(t *testing.T) {
	mockServer := setupMockABSServer()
	defer mockServer.Close()

	tests := []struct {
		name        string
		path        string
		payload     map[string]interface{}
		expectError bool
		checkBody   func([]byte) error
	}{
		{
			name: "successful POST with payload",
			path: "/api/libraries",
			payload: map[string]interface{}{
				"name": "Test Library",
				"folders": []map[string]interface{}{
					{"fullPath": "/audiobooks"},
				},
			},
			expectError: false,
			checkBody: func(body []byte) error {
				if !strings.Contains(string(body), "new-lib-123") {
					return fmt.Errorf("expected 'new-lib-123' in body, got: %s", string(body))
				}
				if !strings.Contains(string(body), "Test Library") {
					return fmt.Errorf("expected 'Test Library' in body, got: %s", string(body))
				}
				return nil
			},
		},
		{
			name:        "POST with nil payload",
			path:        "/api/libraries",
			payload:     nil,
			expectError: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			body, err := absPOST(context.Background(), mockServer.URL, "test-token", tt.path, tt.payload)

			if tt.expectError {
				if err == nil {
					t.Error("expected error, got nil")
				}
			} else {
				if err != nil {
					t.Errorf("unexpected error: %v", err)
				}
				if tt.checkBody != nil {
					if err := tt.checkBody(body); err != nil {
						t.Error(err)
					}
				}
			}
		})
	}
}

func TestCreateLibraryHandler(t *testing.T) {
	mockServer := setupMockABSServer()
	defer mockServer.Close()

	baseURL := strings.TrimSuffix(mockServer.URL, "/api")

	tests := []struct {
		name        string
		params      map[string]interface{}
		expectError bool
		checkResult func(*mcp.CallToolResult) error
	}{
		{
			name: "create library successfully",
			params: map[string]interface{}{
				"base_url":   baseURL,
				"token":      "test-token",
				"name":       "My Audiobooks",
				"folders":    "/audiobooks,/more-audiobooks",
				"icon":       "audiobooks",
				"media_type": "book",
			},
			expectError: false,
			checkResult: func(result *mcp.CallToolResult) error {
				if len(result.Content) == 0 {
					return fmt.Errorf("expected content, got empty")
				}
				// Check that the response contains the library name
				content := result.Content[0]
				if textContent, ok := content.(mcp.TextContent); ok {
					if !strings.Contains(textContent.Text, "My Audiobooks") {
						return fmt.Errorf("expected 'My Audiobooks' in response, got: %s", textContent.Text)
					}
				}
				return nil
			},
		},
		{
			name: "missing required name parameter",
			params: map[string]interface{}{
				"base_url": baseURL,
				"token":    "test-token",
				"folders":  "/audiobooks",
			},
			expectError: true,
		},
		{
			name: "missing required folders parameter",
			params: map[string]interface{}{
				"base_url": baseURL,
				"token":    "test-token",
				"name":     "My Library",
			},
			expectError: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Create a handler function that matches what's in main.go
			handler := func(ctx context.Context, request mcp.CallToolRequest) (*mcp.CallToolResult, error) {
				baseURL, token, err := getABSConfig(request)
				if err != nil {
					return mcp.NewToolResultError(err.Error()), nil
				}

				name, err := request.RequireString("name")
				if err != nil {
					return mcp.NewToolResultError(err.Error()), nil
				}

				foldersStr, err := request.RequireString("folders")
				if err != nil {
					return mcp.NewToolResultError(err.Error()), nil
				}

				folderPaths := strings.Split(foldersStr, ",")
				folders := make([]map[string]interface{}, len(folderPaths))
				for i, path := range folderPaths {
					folders[i] = map[string]interface{}{
						"fullPath": strings.TrimSpace(path),
					}
				}

				payload := map[string]interface{}{
					"name":    name,
					"folders": folders,
				}

				if icon := request.GetString("icon", ""); icon != "" {
					payload["icon"] = icon
				}
				if mediaType := request.GetString("media_type", ""); mediaType != "" {
					payload["mediaType"] = mediaType
				}
				if provider := request.GetString("provider", ""); provider != "" {
					payload["provider"] = provider
				}

				body, err := absPOST(ctx, baseURL, token, "/libraries", payload)
				if err != nil {
					return mcp.NewToolResultError(err.Error()), nil
				}

				return mcp.NewToolResultText(string(body)), nil
			}

			request := makeRequest(tt.params)
			result, err := handler(context.Background(), request)

			if tt.expectError {
				if err != nil || (result != nil && result.IsError) {
					// Expected error
					return
				}
				t.Error("expected error, got success")
			} else {
				if err != nil {
					t.Errorf("unexpected error: %v", err)
				}
				if result == nil {
					t.Error("expected result, got nil")
				}
				if result.IsError {
					t.Errorf("result returned error: %v", result)
				}
				if tt.checkResult != nil {
					if err := tt.checkResult(result); err != nil {
						t.Error(err)
					}
				}
			}
		})
	}
}

func resultText(t *testing.T, result *mcp.CallToolResult) string {
	t.Helper()
	if len(result.Content) == 0 {
		t.Fatal("expected content, got empty")
	}
	tc, ok := result.Content[0].(mcp.TextContent)
	if !ok {
		t.Fatalf("expected text content, got %T", result.Content[0])
	}
	return tc.Text
}

func TestDeletePodcastEpisodeHandler(t *testing.T) {
	mockServer := setupMockABSServer()
	defer mockServer.Close()

	base := map[string]interface{}{"base_url": mockServer.URL, "token": "test-token", "podcast_id": "pod1", "episode_id": "ep1"}
	with := func(extra map[string]interface{}) map[string]interface{} {
		m := map[string]interface{}{}
		for k, v := range base {
			m[k] = v
		}
		for k, v := range extra {
			m[k] = v
		}
		return m
	}

	tests := []struct {
		name      string
		params    map[string]interface{}
		wantError bool
		wantBody  string
	}{
		{"soft delete by default", base, false, `"hard":""`},
		{"hard delete", with(map[string]interface{}{"hard": true}), false, `"hard":"1"`},
		{"hard=false sends no hard flag", with(map[string]interface{}{"hard": false}), false, `"hard":""`},
		{"missing episode_id", map[string]interface{}{"base_url": mockServer.URL, "token": "t", "podcast_id": "pod1"}, true, ""},
		{"unknown episode", with(map[string]interface{}{"episode_id": "nope"}), true, ""},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := deletePodcastEpisodeHandler(context.Background(), makeRequest(tt.params))
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if result.IsError != tt.wantError {
				t.Fatalf("IsError=%v, want %v: %v", result.IsError, tt.wantError, result)
			}
			if !tt.wantError && !strings.Contains(resultText(t, result), tt.wantBody) {
				t.Errorf("expected %s in body, got %s", tt.wantBody, resultText(t, result))
			}
		})
	}
}

func TestLibraryHandlerSearchQuery(t *testing.T) {
	mockServer := setupMockABSServer()
	defer mockServer.Close()

	handler := libraryHandler([]string{"items", "search"})

	t.Run("q is URL-escaped and sent to /search", func(t *testing.T) {
		result, err := handler(context.Background(), makeRequest(map[string]interface{}{
			"base_url": mockServer.URL, "token": "t", "library_id": "lib1", "q": "my pod & co",
		}))
		if err != nil || result.IsError {
			t.Fatalf("unexpected failure: %v %v", err, result)
		}
		if !strings.Contains(resultText(t, result), `"q":"my pod \u0026 co"`) {
			t.Errorf("unexpected body: %s", resultText(t, result))
		}
	})

	t.Run("without q falls back to generic behaviour", func(t *testing.T) {
		result, err := handler(context.Background(), makeRequest(map[string]interface{}{
			"base_url": mockServer.URL, "token": "t", "library_id": "lib1",
		}))
		if err != nil {
			t.Fatal(err)
		}
		if result.IsError || !strings.Contains(resultText(t, result), "Test Library") {
			t.Errorf("expected plain library fetch, got %s", resultText(t, result))
		}
	})
}

func TestDownloadPodcastEpisodes(t *testing.T) {
	const feed = `{"podcast":{"episodes":[
		{"title":"Alpha","guid":"g1","chapters":[],"enclosure":{"url":"https://cdn.example/a.mp3","type":"audio/mpeg"}},
		{"title":"Beta Part One","guid":"g2","enclosure":{"url":"https://cdn.example/b1.mp3"}},
		{"title":"Repeat","guid":"g3","enclosure":{"url":"https://cdn.example/r1.mp3"}},
		{"title":"Repeat","guid":"g4","enclosure":{"url":"https://cdn.example/r2.mp3"}}
	]}}`

	tests := []struct {
		name       string
		args       map[string]interface{}
		wantGUIDs  []string // nil means nothing may be queued
		wantInText []string
	}{
		{
			name:       "by title ignoring case and by enclosure url",
			args:       map[string]interface{}{"titles": []interface{}{" alpha "}, "enclosure_urls": []interface{}{"https://cdn.example/r2.mp3"}},
			wantGUIDs:  []string{"g1", "g4"},
			wantInText: []string{"Queued 2", "Alpha", "Repeat"},
		},
		{
			name:      "same episode selected twice is queued once",
			args:      map[string]interface{}{"titles": []interface{}{"Alpha"}, "enclosure_urls": []interface{}{"https://cdn.example/a.mp3"}},
			wantGUIDs: []string{"g1"},
		},
		{
			name:       "partial title suggests matches and queues nothing",
			args:       map[string]interface{}{"titles": []interface{}{"Alpha", "beta"}},
			wantInText: []string{"Beta Part One", "https://cdn.example/b1.mp3", "Nothing was queued"},
		},
		{
			name:       "duplicate title lists enclosure urls",
			args:       map[string]interface{}{"titles": []interface{}{"Repeat"}},
			wantInText: []string{"https://cdn.example/r1.mp3", "https://cdn.example/r2.mp3"},
		},
		{
			name:       "unknown enclosure url",
			args:       map[string]interface{}{"enclosure_urls": []interface{}{"https://cdn.example/nope.mp3"}},
			wantInText: []string{"nope.mp3"},
		},
		{
			name:       "no selectors",
			args:       map[string]interface{}{},
			wantInText: []string{"titles or enclosure_urls"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var posted []map[string]interface{}
			var rssFeed string

			mux := http.NewServeMux()
			mux.HandleFunc("GET /api/items/li1", func(w http.ResponseWriter, r *http.Request) {
				io.WriteString(w, `{"media":{"metadata":{"feedUrl":"https://feed.example/rss"}}}`)
			})
			mux.HandleFunc("POST /api/podcasts/feed", func(w http.ResponseWriter, r *http.Request) {
				var body map[string]string
				json.NewDecoder(r.Body).Decode(&body)
				rssFeed = body["rssFeed"]
				io.WriteString(w, feed)
			})
			mux.HandleFunc("POST /api/podcasts/li1/download-episodes", func(w http.ResponseWriter, r *http.Request) {
				if err := json.NewDecoder(r.Body).Decode(&posted); err != nil {
					t.Errorf("body is not a JSON array of objects: %v", err)
				}
				io.WriteString(w, "OK")
			})
			srv := httptest.NewServer(mux)
			defer srv.Close()

			tt.args["base_url"] = srv.URL
			tt.args["token"] = "test-token"
			tt.args["podcast_id"] = "li1"

			result, err := downloadPodcastEpisodesHandler(context.Background(), makeRequest(tt.args))
			if err != nil {
				t.Fatalf("handler error: %v", err)
			}
			text := result.Content[0].(mcp.TextContent).Text

			var guids []string
			for _, ep := range posted {
				guids = append(guids, fmt.Sprint(ep["guid"]))
				if enc, ok := ep["enclosure"].(map[string]interface{}); !ok || enc["url"] == "" {
					t.Errorf("episode posted without enclosure.url: %v", ep)
				}
			}
			if fmt.Sprint(guids) != fmt.Sprint(tt.wantGUIDs) {
				t.Errorf("queued %v, want %v (result: %s)", guids, tt.wantGUIDs, text)
			}
			if result.IsError != (tt.wantGUIDs == nil) {
				t.Errorf("IsError = %v, result: %s", result.IsError, text)
			}
			if tt.wantGUIDs != nil {
				if rssFeed != "https://feed.example/rss" {
					t.Errorf("rssFeed = %q", rssFeed)
				}
				if _, ok := posted[0]["chapters"]; tt.wantGUIDs[0] == "g1" && !ok {
					t.Errorf("episode object not passed through verbatim: %v", posted[0])
				}
			}
			for _, want := range tt.wantInText {
				if !strings.Contains(text, want) {
					t.Errorf("result missing %q: %s", want, text)
				}
			}
		})
	}
}

func TestUpdateProgressHandler(t *testing.T) {
	mockServer := setupMockABSServer()
	defer mockServer.Close()

	base := func(extra map[string]interface{}) map[string]interface{} {
		m := map[string]interface{}{"base_url": mockServer.URL, "token": "t", "item_id": "item1"}
		for k, v := range extra {
			m[k] = v
		}
		return m
	}

	tests := []struct {
		name      string
		params    map[string]interface{}
		wantError bool
		wantPath  string
		wantBody  map[string]interface{}
	}{
		{"book position", base(map[string]interface{}{"progress": 90.0}), false, "/api/me/progress/item1", map[string]interface{}{"currentTime": 90.0}},
		{"episode finished", base(map[string]interface{}{"episode_id": "ep1", "is_finished": true}), false, "/api/me/progress/item1/ep1", map[string]interface{}{"isFinished": true}},
		{"episode unfinished", base(map[string]interface{}{"episode_id": "ep1", "is_finished": false}), false, "/api/me/progress/item1/ep1", map[string]interface{}{"isFinished": false}},
		{"position with duration", base(map[string]interface{}{"episode_id": "ep1", "progress": 10.0, "duration": 100.0}), false, "/api/me/progress/item1/ep1", map[string]interface{}{"currentTime": 10.0, "duration": 100.0}},
		{"nothing to update", base(nil), true, "", nil},
		{"missing item_id", map[string]interface{}{"base_url": mockServer.URL, "token": "t", "is_finished": true}, true, "", nil},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, err := updateProgressHandler(context.Background(), makeRequest(tt.params))
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if result.IsError != tt.wantError {
				t.Fatalf("IsError=%v, want %v: %v", result.IsError, tt.wantError, result)
			}
			if tt.wantError {
				return
			}
			var got struct {
				Path string                 `json:"path"`
				Body map[string]interface{} `json:"body"`
			}
			if err := json.Unmarshal([]byte(resultText(t, result)), &got); err != nil {
				t.Fatal(err)
			}
			if got.Path != tt.wantPath {
				t.Errorf("path=%q, want %q", got.Path, tt.wantPath)
			}
			if !reflect.DeepEqual(got.Body, tt.wantBody) {
				t.Errorf("body=%v, want %v", got.Body, tt.wantBody)
			}
		})
	}
}
