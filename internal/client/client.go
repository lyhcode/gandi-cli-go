package client

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
)

const (
	BaseURL    = "https://api.gandi.net/v5"
	SandboxURL = "https://api.sandbox.gandi.net/v5"
)

// GandiAPIError represents an error response from the Gandi API.
type GandiAPIError struct {
	StatusCode int    `json:"-"`
	Cause      string `json:"cause"`
	Message    string `json:"message"`
}

func (e *GandiAPIError) Error() string {
	if e.Cause != "" {
		return fmt.Sprintf("Gandi API error %d: %s - %s", e.StatusCode, e.Cause, e.Message)
	}
	return fmt.Sprintf("Gandi API error %d: %s", e.StatusCode, e.Message)
}

// Client is an HTTP client for the Gandi v5 API.
type Client struct {
	token      string
	sharingID  string
	baseURL    string
	httpClient *http.Client
}

// NewClient creates a new Gandi API client.
func NewClient(token, sharingID string, sandbox bool) *Client {
	base := BaseURL
	if sandbox {
		base = SandboxURL
	}
	return &Client{
		token:      token,
		sharingID:  sharingID,
		baseURL:    base,
		httpClient: &http.Client{},
	}
}

// Get performs a GET request.
func (c *Client) Get(path string, query url.Values) (json.RawMessage, error) {
	return c.do(http.MethodGet, path, query, nil, "application/json")
}

// GetPlain performs a GET request with Accept: text/plain.
func (c *Client) GetPlain(path string, query url.Values) (string, error) {
	req, err := c.newRequest(http.MethodGet, path, query, nil)
	if err != nil {
		return "", err
	}
	req.Header.Set("Accept", "text/plain")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return "", fmt.Errorf("request failed: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", fmt.Errorf("reading response body: %w", err)
	}

	if resp.StatusCode >= 400 {
		apiErr := &GandiAPIError{StatusCode: resp.StatusCode}
		if jsonErr := json.Unmarshal(body, apiErr); jsonErr != nil {
			apiErr.Message = string(body)
		}
		return "", apiErr
	}

	return string(body), nil
}

// Post performs a POST request.
func (c *Client) Post(path string, query url.Values, payload any) (json.RawMessage, error) {
	return c.doWithBody(http.MethodPost, path, query, payload)
}

// Put performs a PUT request.
func (c *Client) Put(path string, query url.Values, payload any) (json.RawMessage, error) {
	return c.doWithBody(http.MethodPut, path, query, payload)
}

// Patch performs a PATCH request.
func (c *Client) Patch(path string, query url.Values, payload any) (json.RawMessage, error) {
	return c.doWithBody(http.MethodPatch, path, query, payload)
}

// Delete performs a DELETE request.
func (c *Client) Delete(path string, query url.Values) (json.RawMessage, error) {
	return c.do(http.MethodDelete, path, query, nil, "application/json")
}

func (c *Client) doWithBody(method, path string, query url.Values, payload any) (json.RawMessage, error) {
	var bodyReader io.Reader
	if payload != nil {
		data, err := json.Marshal(payload)
		if err != nil {
			return nil, fmt.Errorf("marshaling request body: %w", err)
		}
		bodyReader = strings.NewReader(string(data))
	}
	return c.do(method, path, query, bodyReader, "application/json")
}

func (c *Client) newRequest(method, path string, query url.Values, body io.Reader) (*http.Request, error) {
	u, err := url.Parse(c.baseURL + path)
	if err != nil {
		return nil, fmt.Errorf("parsing URL: %w", err)
	}

	q := u.Query()
	if c.sharingID != "" {
		q.Set("sharing_id", c.sharingID)
	}
	if query != nil {
		for k, vs := range query {
			for _, v := range vs {
				q.Set(k, v)
			}
		}
	}
	u.RawQuery = q.Encode()

	req, err := http.NewRequest(method, u.String(), body)
	if err != nil {
		return nil, fmt.Errorf("creating request: %w", err)
	}

	req.Header.Set("Authorization", "Bearer "+c.token)
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}

	return req, nil
}

func (c *Client) do(method, path string, query url.Values, body io.Reader, accept string) (json.RawMessage, error) {
	req, err := c.newRequest(method, path, query, body)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Accept", accept)

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("request failed: %w", err)
	}
	defer resp.Body.Close()

	// 204 No Content
	if resp.StatusCode == http.StatusNoContent {
		return nil, nil
	}

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("reading response body: %w", err)
	}

	// 4xx / 5xx
	if resp.StatusCode >= 400 {
		apiErr := &GandiAPIError{StatusCode: resp.StatusCode}
		if jsonErr := json.Unmarshal(respBody, apiErr); jsonErr != nil {
			apiErr.Message = string(respBody)
		}
		return nil, apiErr
	}

	return json.RawMessage(respBody), nil
}
