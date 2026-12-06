package mcp

import (
	"bufio"
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"sync"
)

type mcpClient interface {
	call(method string, params any) (json.RawMessage, error)
	close()
}

type httpClient struct {
	url       string
	sessionID string
	client    *http.Client
	mu        sync.Mutex
	nextID    int
}

func startHTTP(spec ServerSpec) (*httpClient, error) {
	if spec.URL == "" {
		return nil, errors.New("servidor HTTP sem url")
	}
	c := &httpClient{url: spec.URL, client: &http.Client{Timeout: callTimeout}}
	if err := c.handshake(); err != nil {
		return nil, err
	}
	return c, nil
}

func (c *httpClient) handshake() error {
	params := map[string]any{
		"protocolVersion": "2024-11-05",
		"capabilities":    map[string]any{},
		"clientInfo":      map[string]any{"name": "legoloop-mcp-proxy", "version": "1.0.0"},
	}
	if _, err := c.call("initialize", params); err != nil {
		return fmt.Errorf("initialize http: %w", err)
	}
	return c.notify("notifications/initialized")
}

func (c *httpClient) notify(method string) error {
	msg, _ := json.Marshal(map[string]any{"jsonrpc": "2.0", "method": method})
	_, _, _, err := c.post(msg)
	return err
}

func (c *httpClient) close() {}

func (c *httpClient) call(method string, params any) (json.RawMessage, error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.nextID++
	id := c.nextID
	msg, _ := json.Marshal(map[string]any{"jsonrpc": "2.0", "id": id, "method": method, "params": params})
	status, ct, body, err := c.post(msg)
	if err != nil {
		return nil, err
	}
	if status >= 400 {
		return nil, fmt.Errorf("http %d: %s", status, strings.TrimSpace(string(body)))
	}
	return parseHTTPReply(ct, body, id)
}

func (c *httpClient) post(payload []byte) (int, string, []byte, error) {
	req, err := http.NewRequest(http.MethodPost, c.url, bytes.NewReader(payload))
	if err != nil {
		return 0, "", nil, err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json, text/event-stream")
	if c.sessionID != "" {
		req.Header.Set("Mcp-Session-Id", c.sessionID)
	}
	resp, err := c.client.Do(req)
	if err != nil {
		return 0, "", nil, err
	}
	defer resp.Body.Close()
	if sid := resp.Header.Get("Mcp-Session-Id"); sid != "" {
		c.sessionID = sid
	}
	body, err := io.ReadAll(io.LimitReader(resp.Body, 4<<20))
	return resp.StatusCode, resp.Header.Get("Content-Type"), body, err
}

func parseHTTPReply(ct string, body []byte, id int) (json.RawMessage, error) {
	if strings.Contains(strings.ToLower(ct), "text/event-stream") {
		return parseSSEReply(body, id)
	}
	return decodeJSONRPCResult(body, id)
}

func parseSSEReply(body []byte, id int) (json.RawMessage, error) {
	sc := bufio.NewScanner(bytes.NewReader(body))
	sc.Buffer(make([]byte, 0, 64*1024), 4<<20)
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		if !strings.HasPrefix(line, "data:") {
			continue
		}
		data := strings.TrimSpace(strings.TrimPrefix(line, "data:"))
		if raw, ok, err := tryDecodeResult([]byte(data), id); ok {
			return raw, err
		}
	}
	return nil, fmt.Errorf("resposta SSE sem id %d", id)
}

func decodeJSONRPCResult(data []byte, id int) (json.RawMessage, error) {
	raw, ok, err := tryDecodeResult(data, id)
	if !ok {
		return nil, fmt.Errorf("resposta HTTP sem id %d", id)
	}
	return raw, err
}

func tryDecodeResult(data []byte, id int) (json.RawMessage, bool, error) {
	var resp struct {
		ID     any             `json:"id"`
		Result json.RawMessage `json:"result"`
		Error  *struct {
			Message string `json:"message"`
		} `json:"error"`
	}
	if json.Unmarshal(data, &resp) != nil || !sameID(resp.ID, id) {
		return nil, false, nil
	}
	if resp.Error != nil {
		return nil, true, errors.New(resp.Error.Message)
	}
	return resp.Result, true, nil
}
