package daemon

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"com.tomerab1.mclawdog/internal/config"
	"com.tomerab1.mclawdog/internal/models"
)

type apiResponse struct {
	Status string          `json:"status"`
	Data   json.RawMessage `json:"data,omitempty"`
	Err    string          `json:"err,omitempty"`
	Msg    string          `json:"msg,omitempty"`
}

type Client struct {
	baseURL    string
	httpClient *http.Client
}

func NewClient(cfg *config.Config) *Client {
	return &Client{
		baseURL: "http://" + cfg.DaemonAddr(),
		httpClient: &http.Client{
			Timeout: 10 * time.Second,
		},
	}
}

func (c *Client) HealthCheck() error {
	resp, err := c.httpClient.Get(c.baseURL + "/api/v1/healtz")
	if err != nil {
		return fmt.Errorf("daemon not reachable: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("health check failed with status %d", resp.StatusCode)
	}

	return nil
}

type CreateSessionOpts struct {
	Command     string               `json:"command"`
	Dir         string               `json:"dir"`
	Matcher     models.MatcherConfig `json:"matcher"`
	Interactive bool                 `json:"interactive,omitempty"`
}

func (c *Client) CreateSession(opts CreateSessionOpts) (*models.Session, error) {
	bodyBytes, _ := json.Marshal(opts)
	body := string(bodyBytes)
	resp, err := c.httpClient.Post(
		c.baseURL+"/api/v1/sessions",
		"application/json",
		strings.NewReader(body),
	)
	if err != nil {
		return nil, fmt.Errorf("failed to create session: %w", err)
	}
	defer resp.Body.Close()

	var apiResp apiResponse
	if err := json.NewDecoder(resp.Body).Decode(&apiResp); err != nil {
		return nil, fmt.Errorf("failed to decode response: %w", err)
	}

	if apiResp.Status != "success" {
		return nil, fmt.Errorf("create session failed: %s", apiResp.Msg)
	}

	var session models.Session
	if err := json.Unmarshal(apiResp.Data, &session); err != nil {
		return nil, fmt.Errorf("failed to decode session: %w", err)
	}

	return &session, nil
}

func (c *Client) ListSessions() ([]models.Session, error) {
	resp, err := c.httpClient.Get(c.baseURL + "/api/v1/sessions")
	if err != nil {
		return nil, fmt.Errorf("failed to list sessions: %w", err)
	}
	defer resp.Body.Close()

	var apiResp apiResponse
	if err := json.NewDecoder(resp.Body).Decode(&apiResp); err != nil {
		return nil, fmt.Errorf("failed to decode response: %w", err)
	}

	if apiResp.Status != "success" {
		return nil, fmt.Errorf("list sessions failed: %s", apiResp.Msg)
	}

	var sessions []models.Session
	if err := json.Unmarshal(apiResp.Data, &sessions); err != nil {
		return nil, fmt.Errorf("failed to decode sessions: %w", err)
	}

	return sessions, nil
}

func (c *Client) GetSession(id string) (*models.Session, error) {
	resp, err := c.httpClient.Get(c.baseURL + "/api/v1/sessions/" + id)
	if err != nil {
		return nil, fmt.Errorf("failed to get session: %w", err)
	}
	defer resp.Body.Close()

	var apiResp apiResponse
	if err := json.NewDecoder(resp.Body).Decode(&apiResp); err != nil {
		return nil, fmt.Errorf("failed to decode response: %w", err)
	}

	if apiResp.Status != "success" {
		return nil, fmt.Errorf("get session failed: %s", apiResp.Msg)
	}

	var session models.Session
	if err := json.Unmarshal(apiResp.Data, &session); err != nil {
		return nil, fmt.Errorf("failed to decode session: %w", err)
	}

	return &session, nil
}

func (c *Client) SendInput(sessionID string, data []byte) error {
	body, _ := json.Marshal(struct {
		Data []byte `json:"data"`
	}{Data: data})

	resp, err := c.httpClient.Post(
		c.baseURL+"/api/v1/sessions/"+sessionID+"/input",
		"application/json",
		bytes.NewReader(body),
	)
	if err != nil {
		return fmt.Errorf("failed to send input: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("send input failed with status %d", resp.StatusCode)
	}

	return nil
}

func (c *Client) StreamLogs(sessionID string) (io.ReadCloser, error) {
	req, err := http.NewRequest("GET", c.baseURL+"/api/v1/sessions/"+sessionID+"/logs/stream", nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	// No timeout for streaming
	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to connect to log stream: %w", err)
	}

	if resp.StatusCode != http.StatusOK {
		resp.Body.Close()
		return nil, fmt.Errorf("stream failed with status %d", resp.StatusCode)
	}

	return resp.Body, nil
}
