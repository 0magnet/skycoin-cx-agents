package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
	"unicode/utf8"

	api "github.com/skycoin/skycoin-cx-agents/agent-server-api-go"
)

// The run_cx code tool, run by the server (question 13). Its output has the
// form and limits of backendstore tool, so an agent sees the same text.
const (
	toolOutputMost       = 7000
	toolProgramTimeout   = 20 * time.Second
	toolProgramPrintMost = 1 << 20
)

// toolResult is one tool run, for the proc event of the log.
type toolResult struct {
	name     string
	command  []string
	exitCode int
	stdout   string
	stderr   string
	runError string
	start    time.Time
	duration time.Duration
}

// toolRun runs code tool name of the run on a copy of its spiffs/ and
// returns what the tool prints.
func (s *server) toolRun(r *run, name string, input []byte) (string, error) {
	s.mu.Lock()
	info := runCopy(r)
	s.mu.Unlock()
	if !containsString(info.CodeTools, name) {
		return "", api.ErrorMake(api.CodePolicyRefused, "run %s has no code tool %q", info.ID, name)
	}
	result := s.toolRunCx(info, input)
	s.mu.Lock()
	if r.turn != nil {
		r.turn.totals.ToolRuns++
	}
	s.mu.Unlock()
	s.toolEvent(r, result)
	return result.output(), nil
}

func (t toolResult) output() string {
	if t.runError != "" && t.command == nil {
		return "Error: " + t.runError
	}
	stderr := t.stderr
	if t.runError != "" && stderr == "" {
		stderr = t.runError
	}
	return textCut(fmt.Sprintf("exit code %d\nstdout:\n%s\nstderr:\n%s", t.exitCode, textCut(t.stdout, 4000), textCut(stderr, 2500)), toolOutputMost)
}

func (s *server) toolRunCx(info api.Run, input []byte) toolResult {
	result := toolResult{name: "run_cx", start: time.Now()}
	defer func() { result.duration = time.Since(result.start) }()
	var args struct {
		Files []string `json:"files"`
		Args  []string `json:"args"`
	}
	if err := json.Unmarshal(input, &args); err != nil {
		result.runError = "run_cx takes {\"files\": [...], \"args\": [...]}: " + err.Error()
		return result
	}
	if len(args.Files) == 0 {
		result.runError = "run_cx needs at least one file in files"
		return result
	}
	var files []string
	for _, f := range args.Files {
		rel, found := strings.CutPrefix(f, "/spiffs/")
		clean, err := pathClean(rel)
		if !found || err != nil || clean == "." {
			result.runError = f + " is not a file below /spiffs/"
			return result
		}
		files = append(files, filepath.FromSlash(clean))
	}
	copyDir, err := os.MkdirTemp(filepath.Join(s.dataDir, "scratch"), "tool-")
	if err != nil {
		result.runError = err.Error()
		return result
	}
	defer os.RemoveAll(copyDir)
	if err := os.CopyFS(copyDir, os.DirFS(s.sandboxSpiffs(info.Sandbox))); err != nil {
		result.runError = err.Error()
		return result
	}
	for i, f := range files {
		if _, err := os.Stat(filepath.Join(copyDir, f)); err != nil {
			result.runError = args.Files[i] + " does not exist"
			return result
		}
	}
	ctx, cancel := context.WithTimeout(context.Background(), toolProgramTimeout)
	defer cancel()
	command := append([]string{"--enable=file"}, files...)
	for _, arg := range args.Args {
		command = append(command, "++"+arg)
	}
	result.command = append([]string{"cx"}, command...)
	stdout := &outputCapped{limit: toolProgramPrintMost}
	stderr := &outputCapped{limit: toolProgramPrintMost}
	cmd := exec.CommandContext(ctx, s.cxPath, command...)
	cmd.Env = childEnvironment()
	cmd.Dir = copyDir
	cmd.Stdout = stdout
	cmd.Stderr = stderr
	cmd.WaitDelay = time.Second
	err = cmd.Run()
	result.stdout = stdout.text.String()
	result.stderr = stderr.text.String()
	switch {
	case stdout.text.Len() >= toolProgramPrintMost || stderr.text.Len() >= toolProgramPrintMost:
		err = fmt.Errorf("cx printed more than %d bytes and was stopped", toolProgramPrintMost)
	case ctx.Err() != nil:
		err = fmt.Errorf("cx ran longer than %s and was stopped", toolProgramTimeout)
	}
	var exitErr *exec.ExitError
	if errors.As(err, &exitErr) {
		result.exitCode = exitErr.ExitCode()
	} else if err != nil {
		result.exitCode = -1
		result.runError = err.Error()
	}
	return result
}

// textCut keeps the first limit bytes of s, cut at a character boundary,
// and says how many it left out.
func textCut(s string, limit int) string {
	if len(s) <= limit {
		return s
	}
	cut := limit
	for cut > 0 && !utf8.RuneStart(s[cut]) {
		cut--
	}
	return fmt.Sprintf("%s\n[%d more bytes not shown]", s[:cut], len(s)-cut)
}

// toolEvent writes the proc event of a tool run to the run's log (T58c).
func (s *server) toolEvent(r *run, result toolResult) {}
