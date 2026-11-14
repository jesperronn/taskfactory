package paths

import (
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

// TestNoPathLiterals fails when production code spells a task state path as a
// string literal instead of asking this package: a literal that is exactly
// "tasks" or ".taskfactory", or that starts with "tasks/" or ".taskfactory/".
// Prose that merely mentions a path, such as help text and error messages, does
// not start with one of those and is not flagged.
func TestNoPathLiterals(t *testing.T) {
	found, err := findPathLiterals(filepath.Join("..", ".."))
	if err != nil {
		t.Fatal(err)
	}
	for _, f := range found {
		t.Errorf("hardcoded task path literal; use internal/paths: %s", f)
	}
}

// TestNoPathLiteralsSkipsWorktrees checks that a stale agent or task worktree
// holding an old copy of the code is not scanned, while the same file outside a
// worktree is still reported.
func TestNoPathLiteralsSkipsWorktrees(t *testing.T) {
	root := t.TempDir()
	const src = "package x\n\nvar p = \"tasks/x\"\n"
	write := func(rel string) {
		path := filepath.Join(root, rel)
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(src), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	write(filepath.Join(".claude", "worktrees", "x", "bad.go"))
	write(filepath.Join(".taskfactory", "worktrees", "y", "bad.go"))
	write(filepath.Join("pkg", "bad.go"))

	found, err := findPathLiterals(root)
	if err != nil {
		t.Fatal(err)
	}
	want := filepath.Join("pkg", "bad.go")
	if len(found) != 1 || !strings.Contains(found[0], want) {
		t.Fatalf("findPathLiterals reported %q, want exactly one finding in %s", found, want)
	}
}

// findPathLiterals walks root and returns one "position: literal" entry for
// each forbidden task path literal in non-test Go files. Separate checkouts
// kept under .claude/worktrees and .taskfactory/worktrees are skipped.
func findPathLiterals(root string) ([]string, error) {
	var found []string
	fset := token.NewFileSet()
	err := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, _ := filepath.Rel(root, path)
		if d.IsDir() {
			switch rel {
			case ".git", ".taskfactory", "tasks", filepath.Join("internal", "paths"),
				filepath.Join(".claude", "worktrees"), filepath.Join(".taskfactory", "worktrees"):
				return filepath.SkipDir
			}
			return nil
		}
		if !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
			return nil
		}
		file, err := parser.ParseFile(fset, path, nil, 0)
		if err != nil {
			return err
		}
		ast.Inspect(file, func(n ast.Node) bool {
			lit, ok := n.(*ast.BasicLit)
			if !ok || lit.Kind != token.STRING {
				return true
			}
			value, err := strconv.Unquote(lit.Value)
			if err != nil {
				return true
			}
			if value == "tasks" || value == ".taskfactory" || strings.HasPrefix(value, "tasks/") || strings.HasPrefix(value, ".taskfactory/") {
				found = append(found, fset.Position(lit.Pos()).String()+": "+lit.Value)
			}
			return true
		})
		return nil
	})
	return found, err
}
