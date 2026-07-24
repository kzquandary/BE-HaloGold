package architecture

import (
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// TestCoreLayersHaveNoExternalImports verifies the documented behavior and guards against regression.
func TestCoreLayersHaveNoExternalImports(t *testing.T) {
	root := filepath.Clean("..")
	for _, layer := range []string{"domain", "application"} {
		err := filepath.Walk(filepath.Join(root, layer), func(path string, info os.FileInfo, err error) error {
			if err != nil {
				return err
			}
			if info.IsDir() || !strings.HasSuffix(path, ".go") {
				return nil
			}
			file, err := parser.ParseFile(token.NewFileSet(), path, nil, parser.ImportsOnly)
			if err != nil {
				return err
			}
			for _, imported := range file.Imports {
				value := strings.Trim(imported.Path.Value, `"`)
				if strings.Contains(value, ".") && !strings.HasPrefix(value, "github.com/halogold/halogold-backend/") {
					t.Errorf("core layer %s imports external package %s", path, value)
				}
			}
			return nil
		})
		if err != nil {
			t.Fatal(err)
		}
	}
}
