// Package nodeapi is the only place in this service that talks to the
// outside world for student data. Per the assignment requirements, this
// service must never touch the database directly - it authenticates
// against the Node.js backend exactly like the React frontend does
// (login, then cookie + X-CSRF-Token on every request) and reads the
// JSON the backend already exposes.
package nodeapi

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"sync"
	"time"
)

// Client is a small authenticated HTTP client for the Node.js backend.
// The Node API marks its auth cookies Secure (see backend/src/cookie.js),
// which Go's standard cookiejar would silently drop on a plain http://
// connection. To avoid that trap, cookies are tracked manually here from
// the raw Set-Cookie headers instead of relying on net/http/cookiejar.
type Client struct {
	baseURL  string
	username string
	password string

	httpClient *http.Client

	mu        sync.Mutex
	cookies   map[string]string
	csrfToken string
}

func New(baseURL, username, password string) *Client {
	return &Client{
		baseURL:  strings.TrimRight(baseURL, "/"),
		username: username,
		password: password,
		httpClient: &http.Client{
			Timeout: 10 * time.Second,
		},
		cookies: make(map[string]string),
	}
}

// GetStudent fetches a single student's profile from the Node API.
func (c *Client) GetStudent(ctx context.Context, id string) (*Student, error) {
	body, status, err := c.authenticatedGet(ctx, "/students/"+id)
	if err != nil {
		return nil, err
	}

	if status == http.StatusNotFound {
		return nil, &NotFoundError{ID: id}
	}
	if status != http.StatusOK {
		return nil, fmt.Errorf("node api returned %d: %s", status, extractMessage(body))
	}

	var student Student
	if err := json.Unmarshal(body, &student); err != nil {
		return nil, fmt.Errorf("decode student response: %w", err)
	}
	return &student, nil
}

// authenticatedGet performs a GET request, logging in first if there is
// no active session, and transparently refreshing/re-authenticating once
// if the access token has expired.
func (c *Client) authenticatedGet(ctx context.Context, path string) ([]byte, int, error) {
	c.mu.Lock()
	hasSession := len(c.cookies) > 0
	c.mu.Unlock()

	if !hasSession {
		if err := c.login(ctx); err != nil {
			return nil, 0, err
		}
	}

	body, status, err := c.get(ctx, path)
	if err != nil {
		return nil, 0, err
	}
	if status != http.StatusUnauthorized {
		return body, status, nil
	}

	// Access token expired. Try a token refresh first; if the refresh
	// token itself is no longer valid, fall back to a full re-login.
	if refreshErr := c.refresh(ctx); refreshErr != nil {
		if loginErr := c.login(ctx); loginErr != nil {
			return nil, 0, fmt.Errorf("session expired and re-login failed: %w", loginErr)
		}
	}

	return c.get(ctx, path)
}

func (c *Client) get(ctx context.Context, path string) ([]byte, int, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.baseURL+path, nil)
	if err != nil {
		return nil, 0, err
	}

	c.mu.Lock()
	for name, value := range c.cookies {
		req.AddCookie(&http.Cookie{Name: name, Value: value})
	}
	if c.csrfToken != "" {
		req.Header.Set("X-CSRF-Token", c.csrfToken)
	}
	c.mu.Unlock()

	return c.do(req)
}

func (c *Client) login(ctx context.Context) error {
	payload, err := json.Marshal(map[string]string{
		"username": c.username,
		"password": c.password,
	})
	if err != nil {
		return err
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.baseURL+"/auth/login", bytes.NewReader(payload))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")

	body, status, err := c.do(req)
	if err != nil {
		return fmt.Errorf("login request failed: %w", err)
	}
	if status != http.StatusOK {
		return fmt.Errorf("login failed (%d): %s", status, extractMessage(body))
	}
	return nil
}

func (c *Client) refresh(ctx context.Context) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.baseURL+"/auth/refresh", nil)
	if err != nil {
		return err
	}

	c.mu.Lock()
	if rt, ok := c.cookies["refreshToken"]; ok {
		req.AddCookie(&http.Cookie{Name: "refreshToken", Value: rt})
	}
	c.mu.Unlock()

	body, status, err := c.do(req)
	if err != nil {
		return fmt.Errorf("refresh request failed: %w", err)
	}
	if status != http.StatusOK {
		return fmt.Errorf("refresh failed (%d): %s", status, extractMessage(body))
	}
	return nil
}

// do issues the request, captures any Set-Cookie / CSRF state from the
// response, and returns the raw body and status code.
func (c *Client) do(req *http.Request) ([]byte, int, error) {
	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, 0, err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, 0, err
	}

	c.storeCookies(resp)
	return body, resp.StatusCode, nil
}

func (c *Client) storeCookies(resp *http.Response) {
	cookies := resp.Cookies()
	if len(cookies) == 0 {
		return
	}

	c.mu.Lock()
	defer c.mu.Unlock()
	for _, ck := range cookies {
		if ck.Value == "" {
			delete(c.cookies, ck.Name)
			continue
		}
		c.cookies[ck.Name] = ck.Value
		if ck.Name == "csrfToken" {
			c.csrfToken = ck.Value
		}
	}
}

func extractMessage(body []byte) string {
	var e apiErrorResponse
	if err := json.Unmarshal(body, &e); err == nil && e.Error != "" {
		return e.Error
	}
	if len(body) > 200 {
		return string(body[:200])
	}
	return string(body)
}
