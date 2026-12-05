package auth

import (
	"os"
	"path/filepath"
	"testing"
)

func TestCheckKeys(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("SEC51_KEYPATH", dir)

	if err := CheckKeys(); err == nil {
		t.Fatal("expected an error when the keys are missing")
	}

	for _, f := range keyFiles {
		if err := os.WriteFile(filepath.Join(dir, f), []byte("x"), 0600); err != nil {
			t.Fatal(err)
		}
	}

	if err := CheckKeys(); err != nil {
		t.Fatalf("expected no error when the keys exist, got %s", err)
	}
}
