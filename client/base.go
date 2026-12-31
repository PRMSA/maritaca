package client

import (
  "net/http"
  "net/url"
  "maritaca-sdk/environment"
)

type Client struct {
  baseURL string
  apiKey  string
}

func NewClient(platform string) (*Client, error) {
  baseURL, err := environment.GetPlatformBaseURL(platform)
  if err != nil {
    return nil, err
  }

  apiKey, err := environment.GetPlatformAPIKey(platform)
  if err != nil {
    return nil, err
  }

  return &Client{
    baseURL: baseURL,
    apiKey:  apiKey,
  }, nil
}

func (c *Client) CreateGetModelsRequest() (*http.Request, error) {
  modelsListURL, err := url.JoinPath(c.baseURL, "/api/models")
  if err != nil {
    return nil, err
  }

  req, err := http.NewRequest(http.MethodGet, modelsListURL, nil)
  if err != nil {
    return nil, err
  }

  req.Header.Set("Authorization", "Key "+c.apiKey)
  return req, nil
}
