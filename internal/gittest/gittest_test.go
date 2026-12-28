package gittest

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestIsolateDropsInheritedGitEnvironment(t *testing.T) {
	dir := t.TempDir()
	// t.Setenv also restores each variable after the test, including the two
	// that isolate sets.
	for key, value := range map[string]string{
		"GIT_DIR":               filepath.Join(dir, "repo.git"),
		"GIT_WORK_TREE":         dir,
		"GIT_INDEX_FILE":        filepath.Join(dir, "index"),
		"GIT_CONFIG_COUNT":      "1",
		"GIT_CONFIG_KEY_0":      "core.hooksPath",
		"GIT_CONFIG_VALUE_0":    filepath.Join(dir, "hooks"),
		"GIT_CONFIG_PARAMETERS": "'core.hooksPath'='" + filepath.Join(dir, "hooks") + "'",
		"GIT_CONFIG_GLOBAL":     filepath.Join(dir, "gitconfig"),
		"GIT_CONFIG_NOSYSTEM":   "0",
	} {
		t.Setenv(key, value)
	}

	if err := isolate(); err != nil {
		t.Fatalf("isolate: %v", err)
	}

	got := map[string]string{}
	for _, entry := range os.Environ() {
		if key, value, _ := strings.Cut(entry, "="); strings.HasPrefix(key, "GIT_") {
			got[key] = value
		}
	}
	want := map[string]string{
		"GIT_CONFIG_GLOBAL":   os.DevNull,
		"GIT_CONFIG_NOSYSTEM": "1",
	}
	for key, value := range want {
		if got[key] != value {
			t.Errorf("%s = %q, want %q", key, got[key], value)
		}
		delete(got, key)
	}
	for key := range got {
		t.Errorf("%s is still set after isolate", key)
	}
}
