// Package archtest enforces module boundaries so modules can later be split
// into services: each module queries only its own tables, and no package
// imports another module's generated database package.
package archtest

import (
	"go/parser"
	"go/token"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

const root = "../.."

// Table prefix owned by each module's query file.
var owners = map[string]string{
	"identity":      "identity_",
	"catalog":       "catalog_",
	"archive":       "archive_",
	"events":        "events_",
	"contributions": "contributions_",
	"consent":       "consent_",
	"audit":         "audit_",
	"moderation":    "moderation_",
	"learn":         "learn_",
	"media":         "media_",
	"exports":       "exports_",
}

var (
	tableRef   = regexp.MustCompile(`(?i)\b(?:from|join|into|update)\s+([a-z_][a-z0-9_]*)`)
	rowLocking = regexp.MustCompile(`(?i)\bfor\s+(?:no\s+key\s+)?update\b`)
)

func TestQueriesTouchOnlyOwnTables(t *testing.T) {
	files, err := filepath.Glob(filepath.Join(root, "queries", "*.sql"))
	if err != nil || len(files) == 0 {
		t.Fatalf("no query files found: %v", err)
	}
	for _, f := range files {
		module := strings.TrimSuffix(filepath.Base(f), ".sql")
		prefix, ok := owners[module]
		if !ok {
			t.Errorf("%s: add the module to owners in archtest", f)
			continue
		}
		raw, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		src := rowLocking.ReplaceAll(raw, nil)
		ctes := map[string]bool{}
		for _, m := range regexp.MustCompile(`(?i)\b([a-z_]+)\s+as\s*\(`).FindAllStringSubmatch(string(src), -1) {
			ctes[strings.ToLower(m[1])] = true
		}
		for _, m := range tableRef.FindAllStringSubmatch(string(src), -1) {
			table := strings.ToLower(m[1])
			// "ON CONFLICT ... DO UPDATE SET" is not a table.
			if ctes[table] || table == "set" || strings.HasPrefix(table, prefix) {
				continue
			}
			t.Errorf("%s: references table %q owned by another module", f, table)
		}
	}
}

func TestNoCrossModuleDBImports(t *testing.T) {
	internal := filepath.Join(root, "internal")
	err := filepath.WalkDir(internal, func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() || !strings.HasSuffix(path, ".go") {
			return err
		}
		rel, _ := filepath.Rel(internal, path)
		module := strings.Split(filepath.ToSlash(rel), "/")[0]

		file, err := parser.ParseFile(token.NewFileSet(), path, nil, parser.ImportsOnly)
		if err != nil {
			return err
		}
		for _, imp := range file.Imports {
			p := strings.Trim(imp.Path.Value, `"`)
			for owner := range owners {
				if owner != module && p == "hambaa/internal/"+owner+"/"+owner+"db" {
					t.Errorf("%s imports %s: use the %s module's service instead", rel, p, owner)
				}
			}
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}
