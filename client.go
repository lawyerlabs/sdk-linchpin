package accounting

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"strings"
	"time"
)

const maxResponseBody = 1 << 20

// ClientOptions configures a host API client.
type ClientOptions struct {
	BaseURL     string
	BearerToken string
	HTTPClient  *http.Client
}

// Client calls the Linchpin host API.
type Client struct {
	baseURL     *url.URL
	bearerToken string
	httpClient  *http.Client
}

// HTTPError is returned for a non-2xx host response.
type HTTPError struct {
	StatusCode int
	Message    string
	Body       []byte
	API        *APIError
	RequestID  string
	Retryable  bool
}

func (e *HTTPError) Error() string {
	return fmt.Sprintf("host API: %d: %s", e.StatusCode, e.Message)
}

func (e *HTTPError) APIError() APIError {
	if e.API != nil {
		return *e.API
	}
	var apiErr APIError
	if json.Unmarshal(e.Body, &apiErr) == nil {
		return apiErr
	}
	return APIError{Error: e.Message}
}

// NewClient creates a loopback-only host API client.
func NewClient(options ClientOptions) (*Client, error) {
	baseURL, err := url.Parse(options.BaseURL)
	if err != nil || baseURL.Scheme == "" || baseURL.Host == "" {
		return nil, errors.New("base URL must be an absolute HTTP URL")
	}
	if baseURL.Scheme != "http" && baseURL.Scheme != "https" {
		return nil, errors.New("base URL must use HTTP or HTTPS")
	}
	if baseURL.User != nil || baseURL.RawQuery != "" || baseURL.Fragment != "" {
		return nil, errors.New("base URL must not contain userinfo, query, or fragment")
	}
	host := baseURL.Hostname()
	ip := net.ParseIP(host)
	if host != "localhost" && (ip == nil || !ip.IsLoopback()) {
		return nil, errors.New("base URL host must be loopback")
	}
	if options.BearerToken == "" {
		return nil, errors.New("bearer token is required")
	}
	baseURL.Path = strings.TrimRight(baseURL.Path, "/")
	baseURL.RawPath = strings.TrimRight(baseURL.RawPath, "/")
	httpClient := options.HTTPClient
	if httpClient == nil {
		httpClient = &http.Client{Timeout: 10 * time.Second}
	}
	return &Client{baseURL: baseURL, bearerToken: options.BearerToken, httpClient: httpClient}, nil
}

// Get performs a GET request and decodes its JSON response.
func Get[T any](ctx context.Context, client *Client, path string) (T, error) {
	var result T
	err := client.get(ctx, path, &result)
	return result, err
}

// Post performs a POST request with a JSON body and decodes its JSON response.
func Post[Request, Response any](ctx context.Context, client *Client, path string, body Request) (Response, error) {
	var result Response
	err := client.post(ctx, path, body, &result)
	return result, err
}

func firstNonEmpty(values ...string) string {
	for _, value := range values {
		if value != "" {
			return value
		}
	}
	return ""
}

func (c *Client) get(ctx context.Context, path string, result any) error {
	return c.do(ctx, http.MethodGet, path, nil, result)
}

func (c *Client) post(ctx context.Context, path string, body, result any) error {
	var encoded bytes.Buffer
	if err := json.NewEncoder(&encoded).Encode(body); err != nil {
		return fmt.Errorf("encode request JSON: %w", err)
	}
	return c.do(ctx, http.MethodPost, path, &encoded, result)
}

func (c *Client) do(ctx context.Context, method, path string, body io.Reader, result any) error {
	if !strings.HasPrefix(path, "/") || strings.HasPrefix(path, "//") {
		return errors.New("host API path must be absolute")
	}
	requestURL, err := c.baseURL.Parse(path)
	if err != nil {
		return fmt.Errorf("build host API URL: %w", err)
	}
	req, err := http.NewRequestWithContext(ctx, method, requestURL.String(), body)
	if err != nil {
		return fmt.Errorf("create host API request: %w", err)
	}
	req.Header.Set("Authorization", "Bearer "+c.bearerToken)
	req.Header.Set("Accept", "application/json")
	req.Header.Set("Content-Type", "application/json")
	if metadata, ok := ctx.Value(requestMetadataKey{}).(RequestMetadata); ok {
		metadata.headers(req.Header)
	}

	response, err := c.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("host API request: %w", err)
	}
	defer response.Body.Close()

	responseBody, err := readBounded(response.Body)
	if err != nil {
		return err
	}
	if response.StatusCode < http.StatusOK || response.StatusCode >= http.StatusMultipleChoices {
		message := strings.TrimSpace(string(responseBody))
		var apiErr APIError
		if json.Unmarshal(responseBody, &apiErr) == nil {
			if apiErr.Message != "" {
				message = apiErr.Message
			} else if apiErr.Error != "" {
				message = apiErr.Error
			}
		}
		if message == "" {
			message = "HTTP " + response.Status
		}
		retryable := response.StatusCode == http.StatusRequestTimeout || response.StatusCode == http.StatusTooManyRequests || response.StatusCode >= 500
		if apiErr.Retryable != nil {
			retryable = *apiErr.Retryable
		}
		return &HTTPError{
			StatusCode: response.StatusCode,
			Message:    message,
			Body:       responseBody,
			API:        &apiErr,
			RequestID:  firstNonEmpty(response.Header.Get("X-Request-ID"), apiErr.RequestID, apiErr.CorrelationID),
			Retryable:  retryable,
		}
	}
	if response.StatusCode == http.StatusNoContent || result == nil {
		return nil
	}
	if err := json.Unmarshal(responseBody, result); err != nil {
		return fmt.Errorf("decode host API response: %w", err)
	}
	return nil
}

func readBounded(reader io.Reader) ([]byte, error) {
	body, err := io.ReadAll(io.LimitReader(reader, maxResponseBody+1))
	if err != nil {
		return nil, fmt.Errorf("read host API response: %w", err)
	}
	if len(body) > maxResponseBody {
		return nil, fmt.Errorf("host API response exceeds %d bytes", maxResponseBody)
	}
	return body, nil
}

func tenantPath(tenantID string, parts ...string) string {
	segments := []string{"api", HostAPIVersion, "tenants", tenantID}
	segments = append(segments, parts...)
	for i := range segments {
		segments[i] = url.PathEscape(segments[i])
	}
	return "/" + strings.Join(segments, "/")
}
