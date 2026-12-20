package pass

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// fakeBinary writes a shell script standing in for pass-cli and points
// binary at it for the duration of the test.
func fakeBinary(t *testing.T, script string) {
	t.Helper()
	path := filepath.Join(t.TempDir(), "fake-pass-cli")
	if err := os.WriteFile(path, []byte("#!/bin/sh\n"+script+"\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	old := binary
	binary = path
	t.Cleanup(func() { binary = old })
}

func TestRunTimeout(t *testing.T) {
	fakeBinary(t, "exec sleep 10")
	start := time.Now()
	_, err := run(200*time.Millisecond, "anything")
	if err == nil {
		t.Fatal("expected timeout error")
	}
	if !strings.Contains(err.Error(), "timed out after 200ms") {
		t.Fatalf("unexpected error: %v", err)
	}
	if d := time.Since(start); d > 3*time.Second {
		t.Fatalf("timeout took too long: %s", d)
	}
}

func TestRunTimeoutWithChildProcess(t *testing.T) {
	// sh stays as the parent, so killing it leaves sleep holding stdout.
	fakeBinary(t, "sleep 10; echo done")
	start := time.Now()
	_, err := run(200 * time.Millisecond)
	if err == nil || !strings.Contains(err.Error(), "timed out") {
		t.Fatalf("expected timeout error, got %v", err)
	}
	if d := time.Since(start); d > 5*time.Second {
		t.Fatalf("timeout took too long: %s", d)
	}
}

func TestRunStderrError(t *testing.T) {
	fakeBinary(t, "echo 'vault not found' >&2; exit 3")
	_, err := run(5*time.Second, "vault", "list")
	if err == nil {
		t.Fatal("expected error")
	}
	if err.Error() != "pass-cli: vault not found" {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestRunSuccess(t *testing.T) {
	fakeBinary(t, `echo "args: $*"`)
	out, err := run(5*time.Second, "a", "b")
	if err != nil {
		t.Fatal(err)
	}
	if got := strings.TrimSpace(string(out)); got != "args: a b" {
		t.Fatalf("unexpected output: %q", got)
	}
}

func TestRunWithInputPassesStdin(t *testing.T) {
	fakeBinary(t, "cat")
	out, err := runWithInput(5*time.Second, []byte("hello stdin"))
	if err != nil {
		t.Fatal(err)
	}
	if string(out) != "hello stdin" {
		t.Fatalf("unexpected output: %q", out)
	}
}
