package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	agenttrace "github.com/skycoin/skycoin-cx-agents/agenttrace-go"
)

func TestStrictJSONCheck(t *testing.T) {
	for _, valid := range []string{`{}`, ` [1,-0,0.5,1e5,1E-2,"é😀",true,null] `, `"x"`} {
		if err := StrictJSONCheck(valid); err != nil {
			t.Errorf("%s: %v", valid, err)
		}
	}
	for _, invalid := range []string{`{"a":1,}`, `[01]`, `[1.]`, `["\x"]`, `["\ud83d"]`, "[\"\x01\"]", "[\"\xff\"]", `{} x`, string([]byte{0xEF, 0xBB, 0xBF}) + "{}", `[.5]`, `{"a" 1}`} {
		if StrictJSONCheck(invalid) == nil {
			t.Errorf("%q passed", invalid)
		}
	}
}

// TestTapeJSONIsStrict checks every model request, model reply and session
// line of every committed agent tape with StrictJSONCheck. A reply may fail
// only when a [[raw ...]] directive in the inbound messages asked for it. A
// request may hold bytes that are not UTF-8 only where C copies them in and
// the port reported it.
func TestTapeJSONIsStrict(t *testing.T) {
	tapes, err := filepath.Glob("../*-cx.test/*.tape.txt")
	if err != nil || len(tapes) == 0 {
		t.Fatal("no tapes", err)
	}
	checked := 0
	for _, tape := range tapes {
		data, err := os.ReadFile(tape)
		if err != nil {
			t.Fatal(err)
		}
		report, _ := os.ReadFile(strings.TrimSuffix(tape, ".tape.txt") + ".expected-report.txt")
		copiedAsC := strings.Contains(string(report), "json output: ")
		var inbound strings.Builder
		for _, line := range strings.Split(string(data), "\n") {
			if strings.HasPrefix(line, "inbound\t") {
				inbound.WriteString(agenttrace.TapeUnescape(line))
			}
		}
		for n, line := range strings.Split(string(data), "\n") {
			fields := strings.Split(line, "\t")
			if len(fields) != 3 {
				continue
			}
			jsonText := fields[0] == "net-request" || fields[0] == "net-reply" ||
				(fields[0] == "file-append" && strings.HasSuffix(fields[1], ".jsonl"))
			if !jsonText {
				continue
			}
			body := agenttrace.TapeUnescape(fields[2])
			checked++
			if err := StrictJSONCheck(body); err != nil {
				if fields[0] == "net-reply" && strings.Contains(inbound.String(), "[[raw "+fields[1]+" "+body) {
					continue
				}
				if fields[0] != "net-reply" && copiedAsC && err.Error() == "not UTF-8" {
					continue
				}
				t.Errorf("%s line %d %s: %v", tape, n+1, fields[0], err)
			}
		}
	}
	t.Logf("%d JSON texts checked", checked)
}

// sharedModules are the module folders each claw holds as identical copies:
// t0-text, the text and JSON code, and t0-date.
var sharedModules = []string{"t0-text", "t0-date"}

func TestModulesAreShared(t *testing.T) {
	agents := []string{"femtoclaw", "mimiclaw", "zclaw"}
	for _, module := range sharedModules {
		copies := map[string]map[string]string{}
		for _, agent := range agents {
			copies[agent] = map[string]string{}
			paths, err := filepath.Glob(filepath.Join("..", agent+"-cx", module, "*"))
			if err != nil || len(paths) == 0 {
				t.Fatalf("%s-cx has no %s module folder", agent, module)
			}
			for _, path := range paths {
				data, err := os.ReadFile(path)
				if err != nil {
					t.Fatal(err)
				}
				copies[agent][filepath.Base(path)] = string(data)
			}
		}
		for _, agent := range agents[1:] {
			for name, text := range copies["femtoclaw"] {
				if copies[agent][name] != text {
					t.Errorf("%s-cx/%s/%s differs from femtoclaw-cx/%s/%s", agent, module, name, module, name)
				}
			}
			for name := range copies[agent] {
				if _, found := copies["femtoclaw"][name]; !found {
					t.Errorf("%s-cx/%s/%s is not in femtoclaw-cx/%s", agent, module, name, module)
				}
			}
		}
	}
}
