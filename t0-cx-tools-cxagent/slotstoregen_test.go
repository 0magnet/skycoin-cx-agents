package main

import "testing"

// TestGeneratedFilesCurrent fails when a generated file of t0-cx-agent-cx was
// edited by hand or the table changed without go run ./t0-cx-tools-cxagent.
func TestGeneratedFilesCurrent(t *testing.T) {
	stale, err := generatedFilesStale("../t0-cx-agent-cx")
	if err != nil {
		t.Fatal(err)
	}
	for _, fileName := range stale {
		t.Errorf("%s differs from the table, run go run ./t0-cx-tools-cxagent", fileName)
	}
}
