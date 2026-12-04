package main

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"

	api "github.com/skycoin/skycoin-cx-agents/agent-server-api-go"
)

// TestMain makes the test binary the run client, as the server binary is,
// since a server under test names os.Executable in ++host-client-command.
func TestMain(m *testing.M) {
	if len(os.Args) > 1 && os.Args[1] == "client" {
		if err := clientMain(os.Args[2:]); err != nil {
			fmt.Fprintln(os.Stderr, "agent-server client:", err)
			os.Exit(1)
		}
		os.Exit(0)
	}
	os.Exit(m.Run())
}

// turnRunnerCase is a recorded agent run of the agent tests: the spiffs/
// files and clock values of a committed test and the messages of its turns.
type turnRunnerCase struct {
	agent    string
	fixture  string
	messages []string
}

var turnRunnerCases = []turnRunnerCase{
	{"femtoclaw", "../femtoclaw-cx.test/before-after", []string{"Hi, I am Sam", "What time is it? Also read /spiffs/memory/MEMORY.md"}},
	{"cx-agent", "../cx-agent-cx.test/replay-determinism", []string{
		"Read /spiffs/notes/a.txt and tell me the time.",
		`Edit and list. [[tool edit_file {"path":"/spiffs/notes/a.txt","old_string":"line two","new_string":"line 2"}]] [[tool list_dir {"prefix":"/spiffs/notes/"}]] [[then]] [[tool list_dir {}]] [[tool get_current_time {}]]`,
		// A failed model request ends cx-agent with os.Exit(1).
		"This one fails. [[status 502]]",
	}},
}

// turnRunnerTurn is what a runner left of one turn.
type turnRunnerTurn struct {
	exitCode int
	tape     []byte
	stdout   []byte
	tree     string
	// interruptedTape is the tape a checkpoint left, before the resume.
	interruptedTape []byte
}

// TestTurnRunnerTapeIdentity records the same runs with the process runner
// and the in-process runner, against the stub model, and wants the same
// tape, output, exit code and spiffs/ tree from both. The checkpoint runs
// end the last turn at a model request, which kills the process or cancels
// the in-process run, and resume it from the tape it left.
func TestTurnRunnerTapeIdentity(t *testing.T) {
	cx, err := filepath.Abs("../build/microagents/cx")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(cx); err != nil {
		t.Skip("no cx at ../build/microagents/cx, make cx builds it")
	}
	agentNamesSaved := agentNamesKnown
	agentNamesKnown = append([]string{"cx-agent"}, agentNamesKnown...)
	t.Cleanup(func() { agentNamesKnown = agentNamesSaved })
	for _, c := range turnRunnerCases {
		for _, executor := range []string{api.ExecutorOld, api.ExecutorAuto} {
			for _, checkpoint := range []bool{false, true} {
				name := c.agent + "/" + executor
				if checkpoint {
					name += "/checkpoint"
				}
				t.Run(name, func(t *testing.T) {
					turnRunnerCompare(t, turnRunnerRecord(t, cx, turnRunnerKindCommand, c, executor, checkpoint), turnRunnerRecord(t, cx, turnRunnerKindEmbedded, c, executor, checkpoint))
				})
			}
		}
	}
}

// turnRunnerCompare wants the turns of the in-process runner, embedded, to
// be those of the process runner, command.
func turnRunnerCompare(t *testing.T, command, embedded []turnRunnerTurn) {
	t.Helper()
	if len(embedded) != len(command) {
		t.Fatalf("%d turns, process runner %d", len(embedded), len(command))
	}
	if !bytes.Contains(command[0].tape, []byte("net-reply\t200")) {
		t.Fatalf("the process runner's first tape has no model reply:\n%s", command[0].tape)
	}
	for i := range command {
		want, got := command[i], embedded[i]
		t.Logf("turn %d: exit code %d, tape %d bytes, interrupted tape %d bytes, output %q", i+1, want.exitCode, len(want.tape), len(want.interruptedTape), want.stdout)
		if got.exitCode != want.exitCode {
			t.Errorf("turn %d: exit code %d, process runner %d", i+1, got.exitCode, want.exitCode)
		}
		if !bytes.Equal(got.tape, want.tape) {
			t.Errorf("turn %d: the tapes differ\nprocess:\n%s\nin-process:\n%s", i+1, want.tape, got.tape)
		}
		if !bytes.Equal(got.interruptedTape, want.interruptedTape) {
			t.Errorf("turn %d: the interrupted tapes differ\nprocess:\n%s\nin-process:\n%s", i+1, want.interruptedTape, got.interruptedTape)
		}
		if !bytes.Equal(got.stdout, want.stdout) {
			t.Errorf("turn %d: the output differs\nprocess: %q\nin-process: %q", i+1, want.stdout, got.stdout)
		}
		if got.tree != want.tree {
			t.Errorf("turn %d: spiffs/ tree %s, process runner %s", i+1, got.tree, want.tree)
		}
	}
}

// turnRunnerRecord records c on a new server with the runner of kind and
// returns its turns. With checkpoint the last turn is paused at its first
// model request, checkpointed by the hold limit and resumed.
func turnRunnerRecord(t *testing.T, cx, kind string, c turnRunnerCase, executor string, checkpoint bool) []turnRunnerTurn {
	t.Helper()
	s, h := serverTest(t, cx, func(o *serverOptions) {
		o.turnRunnerKind = kind
		if checkpoint {
			o.holdSeconds = 1
		}
	})
	if kind == turnRunnerKindEmbedded {
		// The in-process runner must answer the client in Go, never start it.
		s.clientBinary = filepath.Join(t.TempDir(), "no-such-client")
	}
	client := api.ClientMake(h.URL, s.token)
	if _, err := client.SandboxCreate(api.SandboxCreate{Name: "tape"}); err != nil {
		t.Fatal(err)
	}
	matches, err := filepath.Glob(c.fixture + ".spiffs+*")
	if err != nil {
		t.Fatal(err)
	}
	for _, match := range matches {
		content, err := os.ReadFile(match)
		if err != nil {
			t.Fatal(err)
		}
		path := strings.ReplaceAll(strings.TrimPrefix(match, c.fixture+".spiffs+"), "+", "/")
		if _, err := client.FileWrite("tape", path, content); err != nil {
			t.Fatal(err)
		}
	}
	var clock []int64
	clockText, err := os.ReadFile(c.fixture + ".clock.txt")
	if err != nil {
		t.Fatal(err)
	}
	for _, line := range strings.Fields(string(clockText)) {
		second, err := strconv.ParseInt(line, 10, 64)
		if err != nil {
			t.Fatal(err)
		}
		clock = append(clock, second)
	}
	maxCost := 0.0
	started, err := client.RunStart(api.RunStart{Sandbox: "tape", Agent: c.agent, Message: c.messages[0], Mode: api.ModeRecord, Backend: api.BackendStub, Cache: api.CacheOff, Executor: executor, Clock: clock, MaxCostUSD: &maxCost})
	if err != nil {
		t.Fatal(err)
	}
	ended := turnRunnerWait(t, client, started.ID)
	for i, message := range c.messages[1:] {
		if _, err := client.RunSend(started.ID, message); err != nil {
			t.Fatal(err)
		}
		if checkpoint && i == len(c.messages)-2 {
			// The turn compiles for longer than this takes, so the pause is
			// asked before its first model request.
			if _, err := client.RunPause(started.ID); err != nil {
				t.Fatal(err)
			}
			held := turnRunnerWait(t, client, started.ID)
			if held.State != api.RunStateCheckpointed || held.Reason != api.ReasonHoldLimit {
				t.Fatalf("%s runner: the paused turn ended %s, %s", kind, held.State, held.Reason)
			}
			if _, err := client.RunResume(started.ID, api.RunResume{}); err != nil {
				t.Fatal(err)
			}
		}
		ended = turnRunnerWait(t, client, started.ID)
	}
	if ended.State != api.RunStateIdle {
		t.Fatalf("%s runner: run %s, %s", kind, ended.State, ended.Reason)
	}
	var turns []turnRunnerTurn
	for _, turn := range ended.Turns {
		read := func(suffix string) []byte {
			content, err := os.ReadFile(filepath.Join(s.runDir(started.ID), fmt.Sprintf("turn-%d.%s", turn.N, suffix)))
			if err != nil {
				t.Fatal(err)
			}
			return content
		}
		recorded := turnRunnerTurn{exitCode: turn.ExitCode, tape: read("tape"), stdout: read("stdout.txt"), tree: turn.EndSnapshot}
		if checkpoint && turn.N == len(ended.Turns) {
			// Only an agent that streams its tape, femtoclaw, leaves one.
			recorded.interruptedTape, _ = os.ReadFile(filepath.Join(s.runDir(started.ID), fmt.Sprintf("turn-%d.interrupted.tape", turn.N)))
		}
		turns = append(turns, recorded)
	}
	return turns
}

// turnRunnerWait waits until the run's turn has ended.
func turnRunnerWait(t *testing.T, client *api.Client, id string) api.Run {
	t.Helper()
	deadline := time.Now().Add(2 * time.Minute)
	for time.Now().Before(deadline) {
		shown, err := client.RunShow(id)
		if err != nil {
			t.Fatal(err)
		}
		if !api.RunActive(shown.State) {
			return shown
		}
		time.Sleep(50 * time.Millisecond)
	}
	t.Fatalf("run %s did not end", id)
	return api.Run{}
}

func TestOsprocCommandWords(t *testing.T) {
	words, closed := osprocCommandWords("'/a b/agent-server' client -run r1 \"x\"y\tpost\n")
	want := []string{"/a b/agent-server", "client", "-run", "r1", "xy", "post"}
	if !closed || strings.Join(words, "|") != strings.Join(want, "|") {
		t.Fatalf("words %q, %v", words, closed)
	}
	if _, closed := osprocCommandWords("'open"); closed {
		t.Fatal("an unterminated quote was accepted")
	}
}
