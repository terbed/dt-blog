package preview

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"
)

var errNotConnected = errors.New("the preview is still starting")

type Editor interface {
	ShowCurrent(ctx context.Context)
	Jump(location Location) error
	Warn(problem error) error
}

type ClientConfig struct {
	ID         string
	RetryAfter time.Duration
	Timeout    time.Duration
}

type ClientDeps struct {
	HTTP   *http.Client
	Locate func(ctx context.Context) (address string, err error)
}

type Client struct {
	query      string
	retryAfter time.Duration
	timeout    time.Duration
	http       *http.Client
	locate     func(ctx context.Context) (string, error)
	mu         sync.Mutex
	address    string
}

func NewClient(cfg *ClientConfig, deps *ClientDeps) *Client {
	return &Client{query: "?" + url.Values{"id": {cfg.ID}}.Encode(), retryAfter: cfg.RetryAfter, timeout: cfg.Timeout, http: deps.HTTP, locate: deps.Locate}
}

func (c *Client) Follow(ctx context.Context, editor Editor) error {
	warned := false
	for {
		err := c.follow(ctx, editor)
		if err != nil && ctx.Err() == nil && !warned {
			if err := editor.Warn(err); err != nil {
				return err
			}
		}
		warned = err != nil
		select {
		case <-ctx.Done():
			return nil
		case <-time.After(c.retryAfter):
		}
	}
}

func (c *Client) follow(ctx context.Context, editor Editor) error {
	address, err := c.locate(ctx)
	if err != nil {
		return err
	}
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, address+"/__dev/editor"+c.query, nil)
	if err != nil {
		return err
	}
	response, err := c.http.Do(request)
	if err != nil {
		return err
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		return fmt.Errorf("the preview at %s answered %s", address, response.Status)
	}
	c.connect(address)
	defer c.connect("")
	editor.ShowCurrent(ctx)
	events := bufio.NewScanner(response.Body)
	for events.Scan() {
		data, isJump := strings.CutPrefix(events.Text(), "data: ")
		if !isJump {
			continue
		}
		var jump Location
		if err := json.Unmarshal([]byte(data), &jump); err != nil {
			return err
		}
		if err := editor.Jump(jump); err != nil {
			return err
		}
	}
	return nil
}

func (c *Client) Show(ctx context.Context, location Location) error {
	c.mu.Lock()
	address := c.address
	c.mu.Unlock()
	if address == "" {
		return errNotConnected
	}
	body, err := json.Marshal(location)
	if err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(ctx, c.timeout)
	defer cancel()
	request, err := http.NewRequestWithContext(ctx, http.MethodPost, address+"/__dev/show"+c.query, bytes.NewReader(body))
	if err != nil {
		return err
	}
	request.Header.Set("Content-Type", "application/json")
	response, err := c.http.Do(request)
	if err != nil {
		return err
	}
	defer response.Body.Close()
	if response.StatusCode == http.StatusNoContent {
		return nil
	}
	reason, err := io.ReadAll(response.Body)
	return errors.Join(errors.New(strings.TrimSpace(string(reason))), err)
}

func (c *Client) connect(address string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.address = address
}
