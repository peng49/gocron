package tests_test

import (
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// TestDatabaseAccessStaysInModels keeps table names and query building in the
// persistence layer. Actions may own transactions, but they must call models.
func TestDatabaseAccessStaysInModels(t *testing.T) {
	root := moduleRoot(t)
	err := filepath.WalkDir(root, func(path string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if entry.IsDir() {
			switch entry.Name() {
			case ".git", "node_modules", "public", "dev", "resources", "tests":
				return filepath.SkipDir
			}
			return nil
		}
		if !strings.HasSuffix(path, ".go") {
			return nil
		}
		rel, err := filepath.Rel(root, path)
		if err != nil {
			return err
		}
		rel = filepath.ToSlash(rel)
		content, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		text := string(content)

		if strings.HasPrefix(rel, "models/") {
			for _, forbidden := range []string{`"app/actions"`, `"app/handlers/`, `"app/support/`, `"app/services"`} {
				if strings.Contains(text, forbidden) {
					t.Errorf("%s imports %s; models must not depend on actions, handlers, support, or services", rel, forbidden)
				}
			}
			return nil
		}
		if strings.HasPrefix(rel, "database/") {
			return nil
		}

		for _, forbidden := range []string{"db.Table(", "db.Select[", "db.Select("} {
			if strings.Contains(text, forbidden) {
				t.Errorf("%s uses %s; table access belongs in models/", rel, forbidden)
			}
		}
		if strings.HasPrefix(rel, "handlers/") && strings.Contains(text, `"go.laravel.com/db"`) {
			t.Errorf("%s imports go.laravel.com/db; handlers must call an action or model", rel)
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}

func moduleRoot(t *testing.T) string {
	t.Helper()
	wd, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	return filepath.Dir(wd)
}
