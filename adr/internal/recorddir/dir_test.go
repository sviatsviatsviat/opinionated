package recorddir

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"testing"
)

func TestDir_Read(t *testing.T) {
	root := t.TempDir()
	dir := Dir(filepath.Join(root, "decisions"))
	if files, err := dir.Read(); files != nil || err != nil {
		t.Fatalf("a missing directory: files = %v, err = %v; want neither", files, err)
	}
	if err := os.MkdirAll(filepath.Join(string(dir), "sub"), 0o750); err != nil {
		t.Fatal(err)
	}
	for name, text := range map[string]string{"0002-b.md": "b", "0001-a.md": "a"} {
		if err := os.WriteFile(filepath.Join(string(dir), name), []byte(text), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.Symlink("0001-a.md", filepath.Join(string(dir), "0003-link.md")); err != nil {
		t.Skip("symlinks are not available:", err)
	}
	files, err := dir.Read()
	if err != nil {
		t.Fatal(err)
	}
	want := []File{{Name: "0001-a.md", Regular: true, Data: []byte("a")}, {Name: "0002-b.md", Regular: true, Data: []byte("b")}, {Name: "0003-link.md"}, {Name: "sub"}}
	if len(files) != len(want) {
		t.Fatalf("files = %v, want %v", files, want)
	}
	for i, f := range files {
		if f.Name != want[i].Name || f.Regular != want[i].Regular || string(f.Data) != string(want[i].Data) {
			t.Errorf("file %d = %+v, want %+v", i, f, want[i])
		}
	}
}

func TestDir_Path(t *testing.T) {
	if got := Dir("docs/decisions/").Path(""); got != filepath.Join("docs", "decisions") {
		t.Fatalf("Path(\"\") = %q", got)
	}
	if got := Dir("docs").Path("0001-a.md"); got != filepath.Join("docs", "0001-a.md") {
		t.Fatalf("Path = %q", got)
	}
}

func TestDir_Read_file(t *testing.T) {
	path := filepath.Join(t.TempDir(), "decisions")
	if err := os.WriteFile(path, []byte("x"), 0o600); err != nil {
		t.Fatal(err)
	}
	if files, err := Dir(path).Read(); err == nil {
		t.Fatalf("files = %v, err = nil; want an error for a file in place of the directory", files)
	}
}

func TestDir_Create(t *testing.T) {
	dir := Dir(filepath.Join(t.TempDir(), "docs", "decisions"))
	if err := dir.Create("0001-a.md", []byte("a")); err != nil {
		t.Fatalf("in a missing directory: %v", err)
	}
	if err := dir.Create("0001-a.md", []byte("b")); !errors.Is(err, fs.ErrExist) {
		t.Fatalf("an existing file: err = %v, want it to exist", err)
	}
	if got, err := os.ReadFile(dir.Path("0001-a.md")); err != nil || string(got) != "a" {
		t.Fatalf("the file = %q, %v; want it untouched", got, err)
	}
}
