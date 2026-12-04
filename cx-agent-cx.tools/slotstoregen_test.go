package main

import "testing"

// TestGeneratedFilesCurrent fails when a generated file of cx-agent-cx was
// edited by hand or the table changed without go run ./cx-agent-cx.tools.
func TestGeneratedFilesCurrent(t *testing.T) {
	stale, err := generatedFilesStale("../cx-agent-cx")
	if err != nil {
		t.Fatal(err)
	}
	for _, fileName := range stale {
		t.Errorf("%s differs from the table, run go run ./cx-agent-cx.tools", fileName)
	}
}
