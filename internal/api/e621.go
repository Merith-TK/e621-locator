package api

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"time"
)

// Client represents an e621 API client
type Client struct {
	apiKey      string
	userAgent   string
	baseURL     string
	httpClient  *http.Client
	rateLimit   time.Duration
	lastRequest time.Time
}

// NewClient creates a new e621 API client
func NewClient(apiKey, userAgent string, requestsPerSecond int) *Client {
	return &Client{
		apiKey:     apiKey,
		userAgent:  userAgent,
		baseURL:    "https://e621.net",
		httpClient: &http.Client{Timeout: 30 * time.Second},
		rateLimit:  time.Second / time.Duration(requestsPerSecond),
	}
}

// enforceRateLimit ensures we don't exceed the rate limit
func (c *Client) enforceRateLimit() {
	if !c.lastRequest.IsZero() {
		elapsed := time.Since(c.lastRequest)
		if elapsed < c.rateLimit {
			time.Sleep(c.rateLimit - elapsed)
		}
	}
	c.lastRequest = time.Now()
}

// doRequest performs an HTTP request with proper headers and rate limiting
func (c *Client) doRequest(method, endpoint string, params url.Values) ([]byte, error) {
	c.enforceRateLimit()

	reqURL := fmt.Sprintf("%s%s", c.baseURL, endpoint)
	if len(params) > 0 {
		reqURL = fmt.Sprintf("%s?%s", reqURL, params.Encode())
	}

	req, err := http.NewRequest(method, reqURL, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	req.Header.Set("User-Agent", c.userAgent)
	if c.apiKey != "" {
		req.SetBasicAuth(c.apiKey, "")
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to execute request: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response body: %w", err)
	}

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("API returned status %d: %s", resp.StatusCode, string(body))
	}

	return body, nil
}

// SearchByMD5 searches for a post by MD5 hash
func (c *Client) SearchByMD5(md5Hash string) (*PostResponse, error) {
	params := url.Values{}
	params.Set("md5", md5Hash)

	body, err := c.doRequest("GET", "/posts.json", params)
	if err != nil {
		return nil, err
	}

	var response PostResponse
	if err := json.Unmarshal(body, &response); err != nil {
		return nil, fmt.Errorf("failed to parse response: %w", err)
	}

	return &response, nil
}
