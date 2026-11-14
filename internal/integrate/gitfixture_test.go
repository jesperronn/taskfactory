package integrate

import (
	"fmt"
	"os/exec"
	"strings"
)

// git runs git in dir and returns its trimmed combined output. Tests use it as
// fixture plumbing. Production code reaches git through internal/gitx.
func git(dir string, args ...string) (string, error) {
	out, e := gitOutputErr(dir, args...)
	if e != nil {
		return "", fmt.Errorf("git %s: %w: %s", strings.Join(args, " "), e, strings.TrimSpace(out))
	}
	return strings.TrimSpace(out), nil
}

// gitOutputErr runs git in dir and returns its raw combined output and error.
func gitOutputErr(dir string, args ...string) (string, error) {
	c := exec.Command("git", append([]string{"-C", dir}, args...)...)
	out, e := c.CombinedOutput()
	return string(out), e
}
