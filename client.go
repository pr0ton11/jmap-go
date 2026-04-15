package jmap

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"slices"
	"strings"
	"sync"

	"golang.org/x/oauth2"
)

// Client is a JMAP HTTP client that manages authentication, session
// discovery, and API requests.
type Client struct {
	mu sync.Mutex

	// HTTPClient is the underlying HTTP client used for all requests.
	// Set via WithBasicAuth or WithAccessToken for authentication.
	HTTPClient *http.Client

	// SessionEndpoint is the URL of the JMAP Session Resource.
	SessionEndpoint string

	// Session holds the current JMAP Session object, fetched automatically
	// on first request or via Authenticate().
	Session *Session
}

// WithBasicAuth configures the client to use HTTP Basic authentication.
func (c *Client) WithBasicAuth(username, password string) *Client {
	ctx := context.Background()
	auth := username + ":" + password
	t := &oauth2.Token{
		AccessToken: base64.StdEncoding.EncodeToString([]byte(auth)),
		TokenType:   "basic",
	}
	cfg := &oauth2.Config{}
	c.HTTPClient = oauth2.NewClient(ctx, cfg.TokenSource(ctx, t))
	return c
}

// WithAccessToken configures the client to use Bearer token authentication.
func (c *Client) WithAccessToken(token string) *Client {
	ctx := context.Background()
	t := &oauth2.Token{
		AccessToken: token,
		TokenType:   "bearer",
	}
	cfg := &oauth2.Config{}
	c.HTTPClient = oauth2.NewClient(ctx, cfg.TokenSource(ctx, t))
	return c
}

// Authenticate fetches the JMAP Session object from the SessionEndpoint.
// It is called automatically by Do if the Session is nil, but can be
// called explicitly to access Session data before the first request.
func (c *Client) Authenticate() error {
	c.mu.Lock()
	if c.SessionEndpoint == "" {
		c.mu.Unlock()
		return fmt.Errorf("jmap: session endpoint is empty")
	}
	c.mu.Unlock()

	req, err := http.NewRequest("GET", c.SessionEndpoint, nil)
	if err != nil {
		return fmt.Errorf("jmap: create session request: %w", err)
	}

	client := c.httpClient()
	resp, err := client.Do(req)
	if err != nil {
		return fmt.Errorf("jmap: session request: %w", err)
	}
	defer func() { _ = resp.Body.Close() }()

	if resp.StatusCode != http.StatusOK {
		return decodeHTTPError(resp)
	}

	data, err := io.ReadAll(resp.Body)
	if err != nil {
		return fmt.Errorf("jmap: read session response: %w", err)
	}

	s := &Session{}
	if err := json.Unmarshal(data, s); err != nil {
		return fmt.Errorf("jmap: decode session: %w", err)
	}

	c.mu.Lock()
	c.Session = s
	c.mu.Unlock()

	return nil
}

// Do performs a JMAP API request and returns the response. If the session
// has not been fetched yet, Authenticate is called automatically.
func (c *Client) Do(req *Request) (*Response, error) {
	if err := c.ensureSession(); err != nil {
		return nil, err
	}

	// Ensure core capability is always included
	hasCore := slices.Contains(req.Using, CoreURI)
	if !hasCore {
		req.Using = append(req.Using, CoreURI)
	}

	// Verify required capabilities
	c.mu.Lock()
	for _, uri := range req.Using {
		if _, ok := c.Session.RawCapabilities[uri]; !ok {
			c.mu.Unlock()
			return nil, fmt.Errorf("jmap: server does not support capability %q", uri)
		}
	}
	apiURL := c.Session.APIURL
	c.mu.Unlock()

	body, err := json.Marshal(req)
	if err != nil {
		return nil, fmt.Errorf("jmap: marshal request: %w", err)
	}

	ctx := req.Context
	if ctx == nil {
		ctx = context.Background()
	}

	httpReq, err := http.NewRequestWithContext(ctx, "POST", apiURL, bytes.NewReader(body))
	if err != nil {
		return nil, fmt.Errorf("jmap: create API request: %w", err)
	}
	httpReq.Header.Set("Content-Type", "application/json")

	httpResp, err := c.httpClient().Do(httpReq)
	if err != nil {
		return nil, fmt.Errorf("jmap: API request: %w", err)
	}
	defer func() { _ = httpResp.Body.Close() }()

	if httpResp.StatusCode != http.StatusOK {
		return nil, decodeHTTPError(httpResp)
	}

	data, err := io.ReadAll(httpResp.Body)
	if err != nil {
		return nil, fmt.Errorf("jmap: read API response: %w", err)
	}

	resp := &Response{}
	if err := json.Unmarshal(data, resp); err != nil {
		return nil, fmt.Errorf("jmap: decode API response: %w", err)
	}

	return resp, nil
}

// Upload sends binary data to the server and returns the upload metadata.
func (c *Client) Upload(accountID ID, blob io.Reader) (*UploadResponse, error) {
	return c.UploadWithContext(context.Background(), accountID, blob)
}

// UploadWithContext sends binary data to the server with a context.
func (c *Client) UploadWithContext(ctx context.Context, accountID ID, blob io.Reader) (*UploadResponse, error) {
	if err := c.ensureSession(); err != nil {
		return nil, err
	}

	c.mu.Lock()
	url := strings.ReplaceAll(c.Session.UploadURL, "{accountId}", string(accountID))
	c.mu.Unlock()

	req, err := http.NewRequestWithContext(ctx, "POST", url, blob)
	if err != nil {
		return nil, fmt.Errorf("jmap: create upload request: %w", err)
	}
	req.Header.Set("Content-Type", "application/octet-stream")

	resp, err := c.httpClient().Do(req)
	if err != nil {
		return nil, fmt.Errorf("jmap: upload request: %w", err)
	}
	defer func() { _ = resp.Body.Close() }()

	if resp.StatusCode != http.StatusOK {
		return nil, decodeHTTPError(resp)
	}

	data, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("jmap: read upload response: %w", err)
	}

	info := &UploadResponse{}
	if err := json.Unmarshal(data, info); err != nil {
		return nil, fmt.Errorf("jmap: decode upload response: %w", err)
	}

	return info, nil
}

// Download retrieves binary data by blob ID from the server.
func (c *Client) Download(accountID, blobID ID) (io.ReadCloser, error) {
	return c.DownloadWithContext(context.Background(), accountID, blobID)
}

// DownloadWithContext retrieves binary data by blob ID with a context.
func (c *Client) DownloadWithContext(ctx context.Context, accountID, blobID ID) (io.ReadCloser, error) {
	if err := c.ensureSession(); err != nil {
		return nil, err
	}

	c.mu.Lock()
	replacer := strings.NewReplacer(
		"{accountId}", string(accountID),
		"{blobId}", string(blobID),
		"{type}", "application/octet-stream",
		"{name}", "download",
	)
	url := replacer.Replace(c.Session.DownloadURL)
	c.mu.Unlock()

	req, err := http.NewRequestWithContext(ctx, "GET", url, nil)
	if err != nil {
		return nil, fmt.Errorf("jmap: create download request: %w", err)
	}

	resp, err := c.httpClient().Do(req)
	if err != nil {
		return nil, fmt.Errorf("jmap: download request: %w", err)
	}

	if resp.StatusCode != http.StatusOK {
		defer func() { _ = resp.Body.Close() }()
		return nil, decodeHTTPError(resp)
	}

	return resp.Body, nil
}

// ensureSession fetches the session if it hasn't been fetched yet.
func (c *Client) ensureSession() error {
	c.mu.Lock()
	needsAuth := c.Session == nil
	c.mu.Unlock()
	if needsAuth {
		return c.Authenticate()
	}
	return nil
}

// httpClient returns the configured HTTP client, falling back to the default.
func (c *Client) httpClient() *http.Client {
	if c.HTTPClient != nil {
		return c.HTTPClient
	}
	return http.DefaultClient
}

// decodeHTTPError attempts to decode a JMAP RequestError from the response
// body. Falls back to a generic error message.
func decodeHTTPError(resp *http.Response) error {
	contentType := resp.Header.Get("Content-Type")
	if contentType != "application/json" {
		return fmt.Errorf("HTTP %d %s", resp.StatusCode, resp.Status)
	}

	reqErr := &RequestError{}
	if err := json.NewDecoder(resp.Body).Decode(reqErr); err != nil {
		return fmt.Errorf("HTTP %d %s (failed to decode error: %w)", resp.StatusCode, resp.Status, err)
	}
	return reqErr
}
