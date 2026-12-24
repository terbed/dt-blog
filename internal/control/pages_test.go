package control_test

import (
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"time"

	"terbe.dev/site/internal/control"
)

func TestAPageIsAwaitedUntilThePreviewHasIt(t *testing.T) {
	var requests atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(map[bool]int{true: http.StatusOK, false: http.StatusNotFound}[requests.Add(1) == 3])
	}))
	defer server.Close()
	control.NewPages(&control.PagesConfig{Timeout: 5 * time.Second, Retry: time.Millisecond}, &control.PagesDeps{HTTP: server.Client()}).Await(t.Context(), server.URL)
	if got := requests.Load(); got != 3 {
		t.Errorf("asked %d times", got)
	}
}

func TestAPageThatNeverComesIsNotAwaitedForLong(t *testing.T) {
	server := httptest.NewServer(http.NotFoundHandler())
	defer server.Close()
	started := time.Now()
	control.NewPages(&control.PagesConfig{Timeout: 20 * time.Millisecond, Retry: time.Millisecond}, &control.PagesDeps{HTTP: server.Client()}).Await(t.Context(), server.URL)
	if waited := time.Since(started); waited > 2*time.Second {
		t.Errorf("waited %s", waited)
	}
}
