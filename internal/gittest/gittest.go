// Package gittest runs a package's tests apart from the git environment of
// the machine they run on.
package gittest

import (
	"fmt"
	"os"
	"strings"
	"testing"
)

// Main is the body of a TestMain in a package whose tests run git. It
// isolates the test process, and with it every git the tests start, from the
// git environment it was started in, then runs the tests. A test that needs a
// GIT_ variable sets it itself with t.Setenv.
func Main(m *testing.M) {
	if err := isolate(); err != nil {
		fmt.Fprintf(os.Stderr, "isolate git environment: %v\n", err)
		os.Exit(1)
	}
	os.Exit(m.Run())
}

// isolate unsets every inherited GIT_ variable, then turns the global and
// system git config off. Both halves are needed. A go test started from a git
// hook inherits GIT_DIR and GIT_INDEX_FILE, which would point the tests' git
// at the real repo. A core.hooksPath, from the global config or from
// GIT_CONFIG_COUNT, would send a hook install under test into a real folder.
func isolate() error {
	for _, entry := range os.Environ() {
		key, _, _ := strings.Cut(entry, "=")
		if !strings.HasPrefix(key, "GIT_") {
			continue
		}
		if err := os.Unsetenv(key); err != nil {
			return fmt.Errorf("unset %s: %w", key, err)
		}
	}
	for key, value := range map[string]string{
		"GIT_CONFIG_GLOBAL":   os.DevNull,
		"GIT_CONFIG_NOSYSTEM": "1",
	} {
		if err := os.Setenv(key, value); err != nil {
			return fmt.Errorf("set %s: %w", key, err)
		}
	}
	return nil
}
