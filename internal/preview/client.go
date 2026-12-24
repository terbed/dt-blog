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

var errNotConnected = errors.New("no preview is connected; it may still be starting")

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
	Find   func(ctx context.Context) (address string, err error)
}

type Client struct {
	query      string
	retryAfter time.Duration
	timeout    time.Duration
	http       *http.Client
	locate     func(ctx context.Context) (string, error)
	find       func(ctx context.Context) (string, error)
	mu         sync.Mutex
	address    string
}

func NewClient(cfg *ClientConfig, deps *ClientDeps) *Client {
	return &Client{query: "?" + url.Values{"id": {cfg.ID}}.Encode(), retryAfter: cfg.RetryAfter, timeout: cfg.Timeout, http: deps.HTTP, locate: deps.Locate, find: deps.Find}
}

func (c *Client) Follow(ctx context.Context, editor Editor) error {
	warned := false
	search := c.locate
	for {
		stopped, err := c.follow(ctx, search, editor)
		if err != nil && ctx.Err() == nil && !warned {
			if err := editor.Warn(err); err != nil {
				return err
			}
		}
		warned = err != nil
		if stopped {
			search = c.find
		} else if err == nil {
			search = c.locate
		}
		select {
		case <-ctx.Done():
			return nil
		case <-time.After(c.retryAfter):
		}
	}
}

func (c *Client) follow(ctx context.Context, search func(context.Context) (string, error), editor Editor) (stopped bool, err error) {
	address, err := search(ctx)
	if err != nil {
		return false, err
	}
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, address+"/__dev/editor"+c.query, nil)
	if err != nil {
		return false, err
	}
	response, err := c.http.Do(request)
	if err != nil {
		return false, err
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		return false, fmt.Errorf("the preview at %s answered %s", address, response.Status)
	}
	c.connect(address)
	defer c.connect("")
	editor.ShowCurrent(ctx)
	events := bufio.NewScanner(response.Body)
	for events.Scan() {
		if events.Text() == stopEvent {
			return true, nil
		}
		data, isJump := strings.CutPrefix(events.Text(), "data: ")
		if !isJump {
			continue
		}
		var jump Location
		if err := json.Unmarshal([]byte(data), &jump); err != nil {
			return false, err
		}
		if err := editor.Jump(jump); err != nil {
			return false, err
		}
	}
	return false, nil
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
