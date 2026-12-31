package client

import (
  "net/http"
  "os"
  "testing"
)

func TestNewClient(t *testing.T) {
  const (
    platform   = "MARITACA"
    baseURLEnv = "MARITACA_BASE_URL"
    apiKeyEnv  = "MARITACA_API_KEY"
  )

  t.Run("creates client when env vars are set", func(t *testing.T) {
    t.Setenv(baseURLEnv, "https://chat.maritaca.ai")
    t.Setenv(apiKeyEnv, "test-key-123")

    c, err := NewClient(platform)
    if err != nil {
      t.Fatalf("unexpected error: %v", err)
    }
    if c == nil {
      t.Fatal("expected non-nil client, got nil")
    }
    if c.baseURL != "https://chat.maritaca.ai" {
      t.Errorf("expected baseURL %q, got %q", "https://chat.maritaca.ai", c.baseURL)
    }
    if c.apiKey != "test-key-123" {
      t.Errorf("expected apiKey %q, got %q", "test-key-123", c.apiKey)
    }
  })

  t.Run("returns error when base url is not set", func(t *testing.T) {
    t.Setenv(baseURLEnv, "")
    os.Unsetenv(baseURLEnv)
    t.Setenv(apiKeyEnv, "test-key-123")

    c, err := NewClient(platform)
    if err == nil {
      t.Fatalf("expected error when base url is not set, got nil (client: %v)", c)
    }
    if c != nil {
      t.Errorf("expected nil client on error, got %v", c)
    }
  })

  t.Run("returns error when api key is not set", func(t *testing.T) {
    t.Setenv(baseURLEnv, "https://chat.maritaca.ai")
    t.Setenv(apiKeyEnv, "")
    os.Unsetenv(apiKeyEnv)

    c, err := NewClient(platform)
    if err == nil {
      t.Fatalf("expected error when api key is not set, got nil (client: %v)", c)
    }
    if c != nil {
      t.Errorf("expected nil client on error, got %v", c)
    }
  })
}

func TestClientCreateGetModelsRequest(t *testing.T) {
  t.Run("creates valid GET request with auth header", func(t *testing.T) {
    c := &Client{
      baseURL: "https://chat.maritaca.ai",
      apiKey:  "test-key-123",
    }

    req, err := c.CreateGetModelsRequest()
    if err != nil {
      t.Fatalf("unexpected error: %v", err)
    }
    if req == nil {
      t.Fatal("expected non-nil request, got nil")
    }

    if req.Method != http.MethodGet {
      t.Errorf("expected method %q, got %q", http.MethodGet, req.Method)
    }

    expectedURL := "https://chat.maritaca.ai/api/models"
    if req.URL.String() != expectedURL {
      t.Errorf("expected URL %q, got %q", expectedURL, req.URL.String())
    }

    expectedAuth := "Key test-key-123"
    if got := req.Header.Get("Authorization"); got != expectedAuth {
      t.Errorf("expected Authorization %q, got %q", expectedAuth, got)
    }

    if req.Body != nil {
      t.Errorf("expected nil body, got %v", req.Body)
    }
  })

  t.Run("returns error when base url is invalid", func(t *testing.T) {
    c := &Client{
      baseURL: "://invalid-url",
      apiKey:  "test-key-123",
    }

    req, err := c.CreateGetModelsRequest()
    if err == nil {
      t.Fatalf("expected error for invalid base url, got nil (req: %v)", req)
    }
    if req != nil {
      t.Errorf("expected nil request on error, got %v", req)
    }
  })
}
