package main

import (
	"bytes"
	"errors"
	"net/http"
	"os"
	"path/filepath"
	"testing"
)

// roundTripRefused fails every request, so a test that uses it shows the
// run made none.
type roundTripRefused struct{}

func (roundTripRefused) RoundTrip(*http.Request) (*http.Response, error) {
	return nil, errors.New("the network is off in this test")
}

func TestProxyOf(t *testing.T) {
	environment := map[string]string{"ALL_PROXY": "socks5h://127.0.0.1:4445", "HTTPS_PROXY": "http://p:1"}
	getenv := func(name string) string { return environment[name] }
	if proxy := proxyOf(getenv, "http"); proxy != "socks5h://127.0.0.1:4445" {
		t.Fatalf("http %q", proxy)
	}
	if proxy := proxyOf(getenv, "https"); proxy != "http://p:1" {
		t.Fatalf("https %q", proxy)
	}
}

// TestProgramRunReplaysBuiltInAgent replays the same tape with the folder
// argument cx-agent, which runs the sources built into deskrunner.
func TestProgramRunReplaysBuiltInAgent(t *testing.T) {
	tape, err := os.ReadFile("../t0-cx-agent-cx.test/replay-determinism.tape.txt")
	if err != nil {
		t.Fatal(err)
	}
	expected, err := os.ReadFile("../t0-cx-agent-cx.test/replay-determinism.expected-output.txt")
	if err != nil {
		t.Fatal(err)
	}
	folder := t.TempDir()
	if err := os.WriteFile(filepath.Join(folder, "tape.txt"), tape, 0o644); err != nil {
		t.Fatal(err)
	}
	t.Chdir(folder)
	t.Setenv("TMPDIR", t.TempDir())
	var stdout, stderr bytes.Buffer
	client := &http.Client{Transport: roundTripRefused{}}
	code := programRun([]string{"--enable=file,net,osproc", "cx-agent", "++host-calls=replay", "++recording-file=tape.txt"}, &stdout, &stderr, client)
	if code != 0 {
		t.Fatalf("exit %d\nstdout:\n%s\nstderr:\n%s", code, stdout.String(), stderr.String())
	}
	if stdout.String() != string(expected) {
		t.Fatalf("output differs from expected-output.txt\ngot:\n%s", stdout.String())
	}
}
