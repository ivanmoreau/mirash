package module

import (
	"os"
	"path/filepath"
	"testing"
)

func TestResolveLocal(t *testing.T) {
	dir := t.TempDir()
	modDir := filepath.Join(dir, "Lib")
	os.MkdirAll(modDir, 0o755)
	os.WriteFile(filepath.Join(modDir, "Utils.mr"), []byte("double x = x * 2\n"), 0o644)

	main := filepath.Join(dir, "main.mr")
	os.WriteFile(main, []byte("import Lib.Utils\nmain = double 5\n"), 0o644)

	r := NewResolver(main)
	filename, src, err := r.Resolve([]string{"Lib", "Utils"})
	if err != nil {
		t.Fatalf("Resolve failed: %v", err)
	}
	if filepath.Base(filename) != "Utils.mr" {
		t.Fatalf("expected Utils.mr, got %s", filename)
	}
	if string(src) != "double x = x * 2\n" {
		t.Fatalf("unexpected source: %q", string(src))
	}
}

func TestResolveModuleDir(t *testing.T) {
	dir := t.TempDir()
	modDir := filepath.Join(dir, "modules")
	os.MkdirAll(modDir, 0o755)
	os.WriteFile(filepath.Join(modDir, "Prelude.mr"), []byte("id x = x\n"), 0o644)

	t.Setenv("MIRASH_MODULE_DIRECTORY", modDir)

	r := NewResolver(filepath.Join(dir, "main.mr"))
	_, src, err := r.Resolve([]string{"Prelude"})
	if err != nil {
		t.Fatalf("Resolve failed: %v", err)
	}
	if string(src) != "id x = x\n" {
		t.Fatalf("unexpected source: %q", string(src))
	}
}

func TestResolveCycleDetection(t *testing.T) {
	dir := t.TempDir()
	os.WriteFile(filepath.Join(dir, "A.mr"), []byte("x = 1\n"), 0o644)

	r := NewResolver(filepath.Join(dir, "main.mr"))
	_, _, err := r.Resolve([]string{"A"})
	if err != nil {
		t.Fatalf("first resolve failed: %v", err)
	}

	// Second resolve of same module should fail
	_, _, err = r.Resolve([]string{"A"})
	if err == nil {
		t.Fatal("expected cycle error, got nil")
	}
}

func TestResolveNotFound(t *testing.T) {
	r := NewResolver("/tmp/nonexistent/main.mr")
	_, _, err := r.Resolve([]string{"DoesNotExist"})
	if err == nil {
		t.Fatal("expected error, got nil")
	}
}
