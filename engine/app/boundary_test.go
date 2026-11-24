package app_test

import (
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func repoRoot(t *testing.T) string {
	t.Helper()
	_, file, _, ok := runtime.Caller(0)
	if !ok {
		t.Fatal("cannot locate the test file")
	}
	return filepath.Clean(filepath.Join(filepath.Dir(file), "..", ".."))
}

func dirImports(t *testing.T, root, rel string) []string {
	t.Helper()
	dir := filepath.Join(root, rel)
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatalf("read %s: %v", rel, err)
	}
	fset := token.NewFileSet()
	var imports []string
	for _, entry := range entries {
		if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".go") {
			continue
		}
		file, err := parser.ParseFile(fset, filepath.Join(dir, entry.Name()), nil, parser.ImportsOnly)
		if err != nil {
			t.Fatalf("parse %s: %v", entry.Name(), err)
		}
		for _, spec := range file.Imports {
			imports = append(imports, strings.Trim(spec.Path.Value, `"`))
		}
	}
	return imports
}

func TestCoreDoesNotImportEngine(t *testing.T) {
	root := repoRoot(t)
	for _, dir := range []string{
		".", "render", "draw", "widgets", "fonts", "styles", "cache",
		"utils", "sprite_packer", "platform", "uitest", "backend/null",
	} {
		for _, imp := range dirImports(t, root, dir) {
			if strings.HasPrefix(imp, "github.com/Dmitry-dms/mgui/engine") {
				t.Errorf("%s imports engine package %s", dir, imp)
			}
		}
	}
}

func TestEngineCoreHasNoGraphicsBackend(t *testing.T) {
	root := repoRoot(t)
	forbidden := []string{
		"github.com/go-gl/gl",
		"github.com/go-gl/glfw",
		"github.com/Dmitry-dms/mgui/backend/gl",
		"github.com/Dmitry-dms/mgui/backend/glfw",
		"github.com/Dmitry-dms/mgui/engine/render2d",
		"github.com/Dmitry-dms/mgui/engine/editor",
	}
	for _, dir := range []string{
		"engine/scene", "engine/assets", "engine/physics2d", "engine/app",
	} {
		for _, imp := range dirImports(t, root, dir) {
			for _, bad := range forbidden {
				if imp == bad || strings.HasPrefix(imp, bad+"/") {
					t.Errorf("%s imports graphics package %s", dir, imp)
				}
			}
		}
	}
}

func TestNoLegacyDependencies(t *testing.T) {
	root := repoRoot(t)
	forbidden := []string{
		"github.com/Dmitry-dms/mgui/engine/internal",
		"github.com/Dmitry-dms/mgui/engine/pkg/",
		"github.com/inkyblackness/imgui-go",
		"github.com/veandco/go-sdl2",
		"github.com/nuberu/webgl",
	}
	fset := token.NewFileSet()
	err := filepath.WalkDir(root, func(path string, entry os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if entry.IsDir() {
			switch entry.Name() {
			case ".git", "lib", "docs", "saves":
				return filepath.SkipDir
			}
			return nil
		}
		if !strings.HasSuffix(entry.Name(), ".go") {
			return nil
		}
		file, err := parser.ParseFile(fset, path, nil, parser.ImportsOnly)
		if err != nil {
			return err
		}
		for _, spec := range file.Imports {
			imp := strings.Trim(spec.Path.Value, `"`)
			for _, bad := range forbidden {
				if imp == bad || strings.HasPrefix(imp, bad) {
					t.Errorf("%s imports legacy package %s", path, imp)
				}
			}
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}
