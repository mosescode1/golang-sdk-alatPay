package client

import (
	"net/http"
	"slices"
)

type Client struct {
	baseURL       string
	apiKey        string
	bussinessId   string
	secretKey     string
	httpClient    *http.Client
	webhookSecret string
}

func checkNeededValue(value string) bool {
	return value != ""
}

func checkNeededValues(values ...string) bool {
	return !slices.Contains(values, "")
}

func NewClient(BaseURL, APIKey, BussinessId, secretKey string) *Client {

	if !checkNeededValues(APIKey, BussinessId, secretKey) {
		panic("APIKey, BussinessId, and secretKey are required")
	}

	// set a default http client if not provided
	httpClient := http.DefaultClient
	return &Client{
		baseURL:     BaseURL,
		apiKey:      APIKey,
		bussinessId: BussinessId,
		secretKey:   secretKey,
		httpClient:  httpClient,
	}
}

func withWebhookSecret(secret string) func(*Client) {
	return func(c *Client) {
		c.secretKey = secret
	}
}

// WithHttpClient sets the HTTP client for the client. result to default client if not provided
func WithHttpClient(client *http.Client) func(*Client) {
	return func(c *Client) {
		c.httpClient = client
	}
}
