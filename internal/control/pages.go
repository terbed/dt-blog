package control

import (
	"context"
	"net/http"
	"time"
)

type PagesConfig struct {
	Timeout time.Duration
	Retry   time.Duration
}

type PagesDeps struct {
	HTTP *http.Client
}

type Pages struct {
	timeout time.Duration
	retry   time.Duration
	http    *http.Client
}

func NewPages(cfg *PagesConfig, deps *PagesDeps) *Pages {
	return &Pages{timeout: cfg.Timeout, retry: cfg.Retry, http: deps.HTTP}
}

func (p *Pages) Await(ctx context.Context, url string) {
	ctx, cancel := context.WithTimeout(ctx, p.timeout)
	defer cancel()
	for !p.has(ctx, url) {
		select {
		case <-ctx.Done():
			return
		case <-time.After(p.retry):
		}
	}
}

func (p *Pages) has(ctx context.Context, url string) bool {
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return false
	}
	response, err := p.http.Do(request)
	if err != nil {
		return false
	}
	_ = response.Body.Close()
	return response.StatusCode == http.StatusOK
}
