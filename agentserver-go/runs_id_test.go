package agentserver

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

// TestRunIDMakeOrder checks that run ids made in one second sort in the order
// they were made, also after a restart and past the last suffix of a second.
func TestRunIDMakeOrder(t *testing.T) {
	dataDir := t.TempDir()
	now := time.Date(2026, 12, 3, 10, 0, 0, 0, time.UTC)
	s := &server{dataDir: dataDir}
	previous := ""
	for count := 0; count < 2000; count++ {
		id, err := s.runIDMake(now)
		if err != nil {
			t.Fatal(err)
		}
		if !runIDPattern.MatchString(id) || id <= previous {
			t.Fatalf("id %d %q after %q", count, id, previous)
		}
		previous = id
	}
	if err := os.MkdirAll(filepath.Join(dataDir, "runs", "r-20261203T100000-ffff"), 0o700); err != nil {
		t.Fatal(err)
	}
	restarted := &server{dataDir: dataDir}
	id, err := restarted.runIDMake(now)
	if err != nil {
		t.Fatal(err)
	}
	if id != "r-20261203T100001-0000" {
		t.Fatalf("the id after r-20261203T100000-ffff is %q", id)
	}
}
