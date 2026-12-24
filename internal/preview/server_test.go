package preview_test

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"terbe.dev/site/internal/generator"
	"terbe.dev/site/internal/preview"
)

type press struct {
	output generator.Output
	err    error
}

func (p *press) Generate(context.Context) (generator.Output, error) { return p.output, p.err }

type fixture struct {
	press   *press
	server  *preview.Server
	address string
	opened  []string
	open    func(url string) error
}

func start(t *testing.T) *fixture {
	t.Helper()
	fixture := &fixture{open: func(string) error { return nil }, press: &press{output: generator.Output{
		Files: map[string][]byte{
			"/writing/a/index.html": []byte("<html><body>A</body></html>"),
			"/writing/a.md":         []byte("source"),
			"/404.html":             []byte("<body>lost</body>"),
		},
		PageOf: map[string]string{"content/posts/a.md": "/writing/a/"},
	}}}
	fixture.server = preview.NewServer(&preview.ServerConfig{Identity: preview.Identity{Root: "/repo"}, MostBrowsers: 2}, &preview.ServerDeps{
		Generator: fixture.press, Editors: preview.NewEditors(&preview.EditorsConfig{Patience: time.Hour, Most: 2}),
		OpenBrowser: func(url string) error {
			fixture.opened = append(fixture.opened, url)
			return fixture.open(url)
		},
		Log: slog.New(slog.DiscardHandler),
	})
	fixture.server.Rebuild(t.Context(), nil)
	web := httptest.NewServer(fixture.server)
	t.Cleanup(web.Close)
	fixture.address = web.URL
	return fixture
}

func (f *fixture) get(t *testing.T, path string) (status int, body string) {
	t.Helper()
	response, err := http.Get(f.address + path)
	if err != nil {
		t.Fatal(err)
	}
	defer response.Body.Close()
	data, err := io.ReadAll(response.Body)
	if err != nil {
		t.Fatal(err)
	}
	return response.StatusCode, string(data)
}

func (f *fixture) post(t *testing.T, path, contentType, body string) int {
	t.Helper()
	response, err := http.Post(f.address+path, contentType, strings.NewReader(body))
	if err != nil {
		t.Fatal(err)
	}
	defer response.Body.Close()
	return response.StatusCode
}

func (f *fixture) getAs(t *testing.T, path, header, value string) (status int) {
	t.Helper()
	ctx, stop := context.WithCancel(context.Background())
	defer stop()
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, f.address+path, nil)
	if err != nil {
		t.Fatal(err)
	}
	request.Header.Set(header, value)
	response, err := http.DefaultClient.Do(request)
	if err != nil {
		t.Fatal(err)
	}
	defer response.Body.Close()
	return response.StatusCode
}

func (f *fixture) postAs(t *testing.T, path, header, value string) (status int) {
	t.Helper()
	request, err := http.NewRequest(http.MethodPost, f.address+path, strings.NewReader("{}"))
	if err != nil {
		t.Fatal(err)
	}
	request.Header.Set("Content-Type", "application/json")
	request.Header.Set(header, value)
	response, err := http.DefaultClient.Do(request)
	if err != nil {
		t.Fatal(err)
	}
	defer response.Body.Close()
	return response.StatusCode
}

func (f *fixture) listen(t *testing.T, path string) func(into any) {
	t.Helper()
	ctx, stop := context.WithCancel(context.Background())
	t.Cleanup(stop)
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, f.address+path, nil)
	if err != nil {
		t.Fatal(err)
	}
	response, err := http.DefaultClient.Do(request)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { response.Body.Close() })
	reader := bufio.NewReader(response.Body)
	return func(into any) {
		t.Helper()
		line, err := reader.ReadString('\n')
		if err != nil {
			t.Fatal(err)
		}
		if err := json.Unmarshal([]byte(strings.TrimPrefix(line, "data: ")), into); err != nil {
			t.Fatal(err)
		}
		if _, err := reader.ReadString('\n'); err != nil {
			t.Fatal(err)
		}
	}
}

func TestPagesAreServedWithTheLiveScript(t *testing.T) {
	fixture := start(t)
	t.Run("on pages", func(t *testing.T) {
		if status, body := fixture.get(t, "/writing/a/"); status != 200 || !strings.Contains(body, `/__dev/live.js" data-revision="1"`) {
			t.Errorf("got %d %s", status, body)
		}
	})
	t.Run("not on sources", func(t *testing.T) {
		if _, body := fixture.get(t, "/writing/a.md"); body != "source" {
			t.Errorf("got %s", body)
		}
	})
	t.Run("and on the missing page", func(t *testing.T) {
		if status, body := fixture.get(t, "/nowhere/"); status != 404 || !strings.Contains(body, "lost") {
			t.Errorf("got %d %s", status, body)
		}
	})
}

func TestOnlyAssetsAreSharedWithTheComments(t *testing.T) {
	fixture := start(t)
	fixture.press.output.Files["/assets/giscus.css"] = []byte("main {}")
	fixture.server.Rebuild(t.Context(), nil)
	if got := fixture.sharedWith(t, "/assets/giscus.css"); got != "https://giscus.app" {
		t.Errorf("the theme is shared with %q", got)
	}
	if got := fixture.sharedWith(t, "/writing/a/"); got != "" {
		t.Errorf("a page is shared with %q", got)
	}
}

func (f *fixture) sharedWith(t *testing.T, path string) string {
	t.Helper()
	response, err := http.Get(f.address + path)
	if err != nil {
		t.Fatal(err)
	}
	defer response.Body.Close()
	return response.Header.Get("Access-Control-Allow-Origin")
}

func TestAnInvalidEditKeepsTheLastGoodPage(t *testing.T) {
	fixture := start(t)
	states := fixture.listen(t, "/__dev/events")
	var state preview.State
	states(&state)

	fixture.press.output, fixture.press.err = generator.Output{}, errors.New("content/posts/a.md:3: bad date")
	fixture.server.Rebuild(t.Context(), nil)

	states(&state)
	if state.Error != "content/posts/a.md:3: bad date" || state.Revision != 1 {
		t.Errorf("got %+v", state)
	}
	if status, _ := fixture.get(t, "/writing/a/"); status != 200 {
		t.Errorf("got %d", status)
	}
}

func TestASavedFileBringsUpItsPage(t *testing.T) {
	fixture := start(t)
	states := fixture.listen(t, "/__dev/events")
	var state preview.State
	states(&state)

	fixture.server.Rebuild(t.Context(), []preview.Change{{File: "assets/site.css", Line: 1}, {File: "content/posts/a.md", Line: 12}})

	states(&state)
	if state.Revision != 2 || state.Show == nil || *state.Show != (preview.Target{Path: "/writing/a/", Line: 12}) {
		t.Errorf("got %+v", state)
	}
}

func TestTheEditorAsksForAPage(t *testing.T) {
	t.Run("and the browser opens when no page is", func(t *testing.T) {
		fixture := start(t)
		fixture.listen(t, "/__dev/editor?id=1")
		status := fixture.post(t, "/__dev/show?id=1", "application/json", `{"file":"content/posts/a.md","line":9}`)
		if status != 204 || len(fixture.opened) != 1 || fixture.opened[0] != fixture.address+"/writing/a/?line=9" {
			t.Errorf("got %d, opened %v", status, fixture.opened)
		}
	})
	t.Run("and files without one are refused", func(t *testing.T) {
		fixture := start(t)
		fixture.listen(t, "/__dev/editor?id=1")
		if status := fixture.post(t, "/__dev/show?id=1", "application/json", `{"file":"README.md","line":1}`); status != 409 {
			t.Errorf("got %d", status)
		}
	})
}

func TestTheBrowserIsServedWhileItOpens(t *testing.T) {
	fixture := start(t)
	fixture.listen(t, "/__dev/editor?id=1")
	impatient := &http.Client{Timeout: 2 * time.Second}
	fixture.open = func(url string) error {
		response, err := impatient.Get(url)
		if err != nil {
			return err
		}
		return response.Body.Close()
	}
	if status := fixture.post(t, "/__dev/show?id=1", "application/json", `{"file":"content/posts/a.md","line":9}`); status != 204 {
		t.Errorf("got %d", status)
	}
}

func TestAClickInThePageMovesTheEditor(t *testing.T) {
	fixture := start(t)
	jumps := fixture.listen(t, "/__dev/editor?id=1")
	if status := fixture.post(t, "/__dev/edit", "application/json", `{"path":"/writing/a/","line":5}`); status != 204 {
		t.Fatalf("got %d", status)
	}
	var jump preview.Location
	jumps(&jump)
	if jump != (preview.Location{File: "content/posts/a.md", Line: 5}) {
		t.Errorf("got %+v", jump)
	}
}

func TestThePreviewServesALimitedNumberOf(t *testing.T) {
	t.Run("browsers", func(t *testing.T) {
		fixture := start(t)
		fixture.listen(t, "/__dev/events")
		fixture.listen(t, "/__dev/events")
		if status, _ := fixture.get(t, "/__dev/events"); status != 503 {
			t.Errorf("got %d", status)
		}
	})
	t.Run("editors", func(t *testing.T) {
		fixture := start(t)
		fixture.listen(t, "/__dev/editor?id=1")
		fixture.listen(t, "/__dev/editor?id=2")
		fixture.listen(t, "/__dev/editor?id=2")
		if status, _ := fixture.get(t, "/__dev/editor?id=3"); status != 503 {
			t.Errorf("got %d", status)
		}
	})
}

func TestAnAbandonedBuildChangesNothing(t *testing.T) {
	fixture := start(t)
	ctx, stop := context.WithCancel(t.Context())
	stop()
	fixture.press.err = context.Canceled
	fixture.server.Rebuild(ctx, nil)
	var state preview.State
	fixture.listen(t, "/__dev/events")(&state)
	if state.Error != "" || state.Revision != 1 {
		t.Errorf("got %+v", state)
	}
}

func TestOtherSitesCannotDriveTheEditor(t *testing.T) {
	fixture := start(t)
	t.Run("with a form", func(t *testing.T) {
		if status := fixture.post(t, "/__dev/edit", "text/plain", `{"path":"/writing/a/","line":5}`); status != 415 {
			t.Errorf("got %d", status)
		}
	})
	t.Run("by posing as an editor", func(t *testing.T) {
		if status := fixture.getAs(t, "/__dev/editor?id=evil", "Sec-Fetch-Site", "cross-site"); status != 403 {
			t.Errorf("got %d", status)
		}
	})
	t.Run("by listening from another origin", func(t *testing.T) {
		if status := fixture.getAs(t, "/__dev/events", "Origin", "https://evil.example"); status != 403 {
			t.Errorf("got %d", status)
		}
	})
	t.Run("from another port of this machine", func(t *testing.T) {
		if status := fixture.getAs(t, "/__dev/events", "Sec-Fetch-Site", "same-site"); status != 403 {
			t.Errorf("got %d", status)
		}
	})
	t.Run("but may link to a page", func(t *testing.T) {
		if status := fixture.getAs(t, "/writing/a/", "Sec-Fetch-Site", "cross-site"); status != 200 {
			t.Errorf("got %d", status)
		}
	})
	t.Run("and the page itself may listen", func(t *testing.T) {
		if status := fixture.getAs(t, "/__dev/events", "Origin", fixture.address); status != 200 {
			t.Errorf("got %d", status)
		}
	})
	t.Run("through another host name", func(t *testing.T) {
		request := httptest.NewRequest(http.MethodGet, "http://evil.example/writing/a/", nil)
		recorder := httptest.NewRecorder()
		fixture.server.ServeHTTP(recorder, request)
		if recorder.Code != 403 {
			t.Errorf("got %d", recorder.Code)
		}
	})
}
