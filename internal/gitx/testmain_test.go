package gitx

import (
	"os"
	"testing"

	"taskfactory/internal/testgit"
)

// TestMain disables global and system Git configuration for every test in the
// package once. Fixtures set their own identity and commit.gpgsign.
func TestMain(m *testing.M) {
	os.Setenv("GIT_CONFIG_GLOBAL", os.DevNull)
	os.Setenv("GIT_CONFIG_SYSTEM", os.DevNull)
	code := m.Run()
	testgit.Cleanup()
	os.Exit(code)
}
