package client

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/go-resty/resty/v2"
	"github.com/tunv777/kiotviet-client-sdk/errors"
	"github.com/tunv777/kiotviet-client-sdk/internal"
	"github.com/tunv777/kiotviet-client-sdk/types"
)

const (
	DefaultBaseURL    = "https://public.kiotapi.com/"
	DefaultTokenURL   = "https://id.kiotviet.vn/connect/token"
	DefaultAPIVersion = "v1"
	DefaultTimeout    = 30000 // milliseconds
)

// KiotVietClient is the main client for interacting with KiotViet API
type KiotVietClient struct {
	config       *types.ClientConfig
	httpClient   *resty.Client
	tokenManager *internal.TokenManager
}

// New creates a new KiotVietClient instance
func New(config types.ClientConfig) (*KiotVietClient, error) {
	if config.ClientID == "" || config.ClientSecret == "" || config.RetailerName == "" {
		return nil, fmt.Errorf("clientId, clientSecret, and retailerName are required")
	}

	// Set defaults
	if config.BaseURL == "" {
		config.BaseURL = DefaultBaseURL
	}
	if config.TokenURL == "" {
		config.TokenURL = DefaultTokenURL
	}
	if config.APIVersion == "" {
		config.APIVersion = DefaultAPIVersion
	}
	if config.Timeout == 0 {
		config.Timeout = DefaultTimeout
	}

	// Ensure BaseURL doesn't end with /
	config.BaseURL = strings.TrimSuffix(config.BaseURL, "/")

	client := &KiotVietClient{
		config:       &config,
		tokenManager: internal.NewTokenManager(&config),
	}

	client.httpClient = resty.New().
		SetBaseURL(config.BaseURL).
		SetTimeout(time.Duration(config.Timeout) * time.Millisecond).
		OnBeforeRequest(client.beforeRequest).
		OnAfterResponse(client.afterResponse)

	return client, nil
}

// beforeRequest is called before each request to add authentication headers
func (c *KiotVietClient) beforeRequest(client *resty.Client, req *resty.Request) error {
	token, err := c.tokenManager.GetValidToken()
	if err != nil {
		return err
	}

	req.SetHeader("Authorization", "Bearer "+token)
	req.SetHeader("Retailer", c.config.RetailerName)
	req.SetHeader("Content-Type", "application/json")

	return nil
}

// afterResponse handles response errors
func (c *KiotVietClient) afterResponse(client *resty.Client, resp *resty.Response) error {
	if resp.IsSuccess() {
		return nil
	}

	return c.handleError(resp)
}

// handleError converts HTTP errors to specific error types
func (c *KiotVietClient) handleError(resp *resty.Response) error {
	statusCode := resp.StatusCode()
	body := resp.Body()

	var errResp types.ErrorResponse
	var responseBody interface{}
	if err := json.Unmarshal(body, &errResp); err == nil {
		responseBody = errResp
	} else {
		responseBody = string(body)
	}

	message := errResp.ResponseStatus.Message
	if message == "" {
		message = string(body)
	}

	switch statusCode {
	case 400:
		return errors.NewValidationError(message, errResp.ResponseStatus.ErrorCode, responseBody)
	case 401:
		return errors.NewAuthenticationError(message, responseBody)
	case 403:
		return errors.NewForbiddenError(message, responseBody)
	case 404:
		return errors.NewNotFoundError(message, responseBody)
	case 429:
		return errors.NewRateLimitError(message, responseBody)
	default:
		return errors.NewKiotVietAPIError(statusCode, errResp.ResponseStatus.ErrorCode, message, responseBody)
	}
}

// RefreshToken manually triggers a token refresh
func (c *KiotVietClient) RefreshToken() (string, error) {
	return c.tokenManager.RefreshToken()
}

// Get makes a GET request
func (c *KiotVietClient) Get(url string, result interface{}, queryParams map[string]string) error {
	return c.GetContext(context.Background(), url, result, queryParams)
}

// GetContext makes a GET request with context
func (c *KiotVietClient) GetContext(ctx context.Context, url string, result interface{}, queryParams map[string]string) error {
	resp, err := c.httpClient.R().
		SetContext(ctx).
		SetQueryParams(queryParams).
		SetResult(result).
		Get(url)

	if err != nil {
		return err
	}

	if resp.IsError() {
		return c.handleError(resp)
	}

	return nil
}

// Post makes a POST request
func (c *KiotVietClient) Post(url string, body interface{}, result interface{}) error {
	return c.PostContext(context.Background(), url, body, result)
}

// PostContext makes a POST request with context
func (c *KiotVietClient) PostContext(ctx context.Context, url string, body interface{}, result interface{}) error {
	resp, err := c.httpClient.R().
		SetContext(ctx).
		SetBody(body).
		SetResult(result).
		Post(url)

	if err != nil {
		return err
	}

	if resp.IsError() {
		return c.handleError(resp)
	}

	return nil
}

// Put makes a PUT request
func (c *KiotVietClient) Put(url string, body interface{}, result interface{}) error {
	return c.PutContext(context.Background(), url, body, result)
}

// PutContext makes a PUT request with context
func (c *KiotVietClient) PutContext(ctx context.Context, url string, body interface{}, result interface{}) error {
	resp, err := c.httpClient.R().
		SetContext(ctx).
		SetBody(body).
		SetResult(result).
		Put(url)

	if err != nil {
		return err
	}

	if resp.IsError() {
		return c.handleError(resp)
	}

	return nil
}

// Delete makes a DELETE request
func (c *KiotVietClient) Delete(url string, queryParams map[string]string) error {
	return c.DeleteContext(context.Background(), url, queryParams)
}

// DeleteContext makes a DELETE request with context
func (c *KiotVietClient) DeleteContext(ctx context.Context, url string, queryParams map[string]string) error {
	resp, err := c.httpClient.R().
		SetContext(ctx).
		SetQueryParams(queryParams).
		Delete(url)

	if err != nil {
		return err
	}

	if resp.IsError() {
		return c.handleError(resp)
	}

	return nil
}

// GetHTTPClient returns the underlying HTTP client for advanced usage
func (c *KiotVietClient) GetHTTPClient() *resty.Client {
	return c.httpClient
}
