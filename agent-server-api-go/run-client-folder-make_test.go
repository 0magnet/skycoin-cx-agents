package agentserverapi

import (
	"os"
	"path/filepath"
	"testing"
)

func TestFunctionalParentFolderMake(t *testing.T) {
	outside := t.TempDir()
	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, "file"), nil, 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(filepath.Join(root, "old"), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(outside, filepath.Join(root, "link")); err != nil {
		t.Fatal(err)
	}
	for _, c := range []struct {
		file, folder string
		made         bool
	}{
		{"a.txt", ".", true},
		{"new/deep/a.txt", "new/deep", true},
		{"old/a.txt", "old", true},
		{"old/new/a.txt", "old/new", true},
		{"file/x/a.txt", "file/x", false},
		{"link/x/a.txt", "link/x", false},
		{"../up/a.txt", "../up", false},
		{"n1/../../up/a.txt", "n1", false},
		{"/abs/a.txt", "abs", false},
		{"n2/", "n2", false},
		{"n3//a.txt", "n3", false},
		{`n4\x/a.txt`, `n4\x`, false},
	} {
		err := ParentFolderMake(root, c.file)
		if (err == nil) != c.made {
			t.Errorf("%s: %v, want made %v", c.file, err, c.made)
		}
		if found, err := os.Stat(filepath.Join(root, c.folder)); (err == nil && found.IsDir()) != c.made {
			t.Errorf("%s: the folder %s exists %v, want %v", c.file, c.folder, err == nil, c.made)
		}
	}
	if entries, err := os.ReadDir(outside); err != nil || len(entries) != 0 {
		t.Errorf("outside holds %v, %v", entries, err)
	}
}
