package gate_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"terbe.dev/site/internal/gate"
)

func check(ctx context.Context, script string) error {
	return gate.NewGate(&gate.GateConfig{Command: []string{"sh", "-c", script}, Patience: 10 * time.Millisecond}).Check(ctx)
}

func assertSays(t *testing.T, script, want string) {
	t.Helper()
	if err := check(t.Context(), script); err == nil || err.Error() != want {
		t.Errorf("got %v", err)
	}
}

func TestAPassingCheckSaysNothing(t *testing.T) {
	if err := check(t.Context(), "echo ok; echo note >&2"); err != nil {
		t.Error(err)
	}
}

func TestAFailedCheckNamesTheMistakesInTheContentOnce(t *testing.T) {
	assertSays(t, `echo "ok  	terbe.dev/site"
echo "    generator_test.go:67: content/posts/a.md:7: link /x leads nowhere"
echo "content/posts/a.md:7: link /x leads nowhere"
echo "content/posts/b.md:9: bad" >&2; exit 1`,
		"content/posts/a.md:7: link /x leads nowhere\ncontent/posts/b.md:9: bad")
}

func TestAnyOtherFailureShowsTheOutputWithoutWhatPassed(t *testing.T) {
	assertSays(t, `printf 'ok  \tterbe.dev/site/a\t1s\n?   \tterbe.dev/site/b\t[no test files]\n--- FAIL: TestX\nerror: Recipe failed\n'; exit 1`,
		"just check failed\n--- FAIL: TestX\nerror: Recipe failed")
}

func TestAMissingCommandIsSaidPlainly(t *testing.T) {
	err := gate.NewGate(&gate.GateConfig{Command: []string{"no-such-just"}}).Check(t.Context())
	if err == nil || err.Error() != "no-such-just is not installed or not on the PATH" {
		t.Errorf("got %v", err)
	}
}

func TestAnInterruptStopsTheCheck(t *testing.T) {
	ctx, cancel := context.WithTimeout(t.Context(), 20*time.Millisecond)
	defer cancel()
	started := time.Now()
	if err := check(ctx, "sleep 5; true"); !errors.Is(err, context.DeadlineExceeded) || time.Since(started) > 2*time.Second {
		t.Errorf("got %v after %s", err, time.Since(started))
	}
}
