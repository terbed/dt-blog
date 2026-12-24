package lsp

import (
	"bufio"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/textproto"
	"strconv"
	"sync"
)

const largestMessage = 32 << 20

type message struct {
	ID     json.RawMessage `json:"id"`
	Method string          `json:"method"`
	Params json.RawMessage `json:"params"`
}

func (m message) isRequest() bool { return len(m.ID) > 0 && m.Method != "" }

type conn struct {
	input    *textproto.Reader
	output   io.Writer
	mu       sync.Mutex
	requests int
}

func newConn(input io.Reader, output io.Writer) *conn {
	return &conn{input: textproto.NewReader(bufio.NewReader(input)), output: output}
}

func (c *conn) read() (message, error) {
	header, err := c.input.ReadMIMEHeader()
	if err != nil {
		return message{}, err
	}
	length, err := strconv.Atoi(header.Get("Content-Length"))
	if err != nil || length < 0 || length > largestMessage {
		return message{}, errors.New("the editor sent a message without a usable Content-Length")
	}
	body := make([]byte, length)
	if _, err := io.ReadFull(c.input.R, body); err != nil {
		return message{}, err
	}
	var received message
	err = json.Unmarshal(body, &received)
	return received, err
}

func (c *conn) reply(id json.RawMessage, result any) error {
	return c.send(map[string]any{"id": id, "result": result})
}

func (c *conn) refuse(id json.RawMessage, code int, reason string) error {
	return c.send(map[string]any{"id": id, "error": map[string]any{"code": code, "message": reason}})
}

func (c *conn) notify(method string, params any) error {
	return c.send(map[string]any{"method": method, "params": params})
}

func (c *conn) request(method string, params any) error {
	c.mu.Lock()
	c.requests++
	id := c.requests
	c.mu.Unlock()
	return c.send(map[string]any{"id": id, "method": method, "params": params})
}

func (c *conn) send(fields map[string]any) error {
	fields["jsonrpc"] = "2.0"
	body, err := json.Marshal(fields)
	if err != nil {
		return err
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	_, err = fmt.Fprintf(c.output, "Content-Length: %d\r\n\r\n%s", len(body), body)
	return err
}
