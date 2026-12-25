package store

import (
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"maps"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"
)

var (
	jobInsert = regexp.MustCompile(`(?i)\b(INSERT\s+INTO|MERGE\s+INTO|COPY)\s+jobs\.jobs\b`)
	jobUpdate = regexp.MustCompile(`(?is)\bUPDATE\s+(ONLY\s+)?jobs\.jobs\b.*?\bSET\b(.*?)(\bWHERE\b|\bFROM\b|\bRETURNING\b|;|$)`)
	jobText   = regexp.MustCompile(`(?i)\b(title|description|description_hash)\s*=`)
)

func writesJobText(sql string) bool {
	if jobInsert.MatchString(sql) {
		return true
	}
	for _, update := range jobUpdate.FindAllStringSubmatch(sql, -1) {
		if jobText.MatchString(update[2]) {
			return true
		}
	}
	return false
}

// Migration 039 asks every writer of a job's title or text to take the job-write lock first. This
// test finds the writers in the source, so a new one cannot be forgotten.
func TestEveryWriterOfJobTextTakesTheLock(t *testing.T) {
	for sql, want := range map[string]bool{
		"UPDATE jobs.jobs SET locations = $2, description_hash = $3 WHERE id = $1": true,
		"update jobs.jobs\n set title=$2":                                          true,
		"INSERT INTO jobs.jobs (title) VALUES ($1)":                                true,
		"UPDATE jobs.jobs SET posted_at = $2 WHERE title = $1":                     false,
		"UPDATE jobs.job_search SET title = $1":                                    false,
	} {
		if writesJobText(sql) != want {
			t.Errorf("%q: want %t", sql, want)
		}
	}

	root := filepath.Join("..", "..", "..")
	calls := map[string]map[string]bool{} // function -> names it uses, package store only
	writers := map[string]string{}        // function -> file
	err := filepath.WalkDir(root, func(path string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if entry.IsDir() {
			if name := entry.Name(); name == "node_modules" || name == "api" || name == "web" || strings.HasPrefix(name, ".") && len(name) > 2 {
				return filepath.SkipDir
			}
			return nil
		}
		switch {
		case strings.HasSuffix(path, ".sql"):
			raw, err := os.ReadFile(path) // #nosec G304 G122 -- files of this repository
			if err != nil {
				return err
			}
			if writesJobText(string(raw)) {
				writers[entry.Name()] = path
			}
		case strings.HasSuffix(path, ".go") && !strings.HasSuffix(path, "_test.go"):
			file, err := parser.ParseFile(token.NewFileSet(), path, nil, 0)
			if err != nil {
				return err
			}
			inStore := filepath.Base(filepath.Dir(path)) == "store"
			for _, decl := range file.Decls {
				for name, node := range declared(decl) {
					uses, writes := inspect(node)
					if inStore {
						calls[name] = uses
					}
					if writes {
						writers[name] = path
					}
				}
			}
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if got := slices.Sorted(maps.Keys(writers)); !slices.Equal(got, []string{"attach", "insertJob", "queueCoverage", "updateJob"}) {
		t.Errorf("writers of title or text: %v. A new one must take lockJobWrites first, then add it here", got)
	}
	for name, path := range writers {
		if filepath.Base(filepath.Dir(path)) != "store" {
			t.Errorf("%s in %s writes job texts outside the store", name, path)
			continue
		}
		if from := unlockedEntry(calls, name, map[string]bool{}); from != "" {
			t.Errorf("%s can be reached from %s without the job-write lock", name, from)
		}
	}
}

// unlockedEntry follows the callers up to functions that take the lock. It returns the first one
// that nobody calls and that does not take it, or "".
func unlockedEntry(calls map[string]map[string]bool, name string, seen map[string]bool) string {
	if seen[name] || calls[name]["lockJobWrites"] {
		return ""
	}
	seen[name] = true
	called := false
	for caller, uses := range calls {
		if caller == name || !uses[name] {
			continue
		}
		called = true
		if from := unlockedEntry(calls, caller, seen); from != "" {
			return from
		}
	}
	if !called || ast.IsExported(name) {
		return name
	}
	return ""
}

// declared names the functions, constants and variables of one declaration.
func declared(decl ast.Decl) map[string]ast.Node {
	out := map[string]ast.Node{}
	switch d := decl.(type) {
	case *ast.FuncDecl:
		out[d.Name.Name] = d
	case *ast.GenDecl:
		for _, spec := range d.Specs {
			if value, ok := spec.(*ast.ValueSpec); ok {
				out[value.Names[0].Name] = value
			}
		}
	}
	return out
}

func inspect(node ast.Node) (uses map[string]bool, writes bool) {
	uses = map[string]bool{}
	ast.Inspect(node, func(n ast.Node) bool {
		switch n := n.(type) {
		case *ast.Ident:
			uses[n.Name] = true
		case *ast.BasicLit:
			if n.Kind == token.STRING {
				if text, err := strconv.Unquote(n.Value); err == nil && writesJobText(text) {
					writes = true
				}
			}
		}
		return true
	})
	return uses, writes
}
