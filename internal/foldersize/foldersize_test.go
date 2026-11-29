package foldersize

import (
	"context"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestScan(t *testing.T) {
	root := t.TempDir()
	mk := func(p string, n int) {
		full := filepath.Join(root, p)
		os.MkdirAll(filepath.Dir(full), 0o755)
		os.WriteFile(full, make([]byte, n), 0o644)
	}
	mk("a/x/1.bin", 3_000_000)
	mk("a/y/2.bin", 1_000_000)
	mk("b/3.bin", 500_000)
	mk("racine.bin", 100)
	r, err := Scan(context.Background(), root, time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	if len(r.TopLevel) != 2 || r.TopLevel[0].Path != filepath.Join(root, "a") || r.TopLevel[0].Bytes != 4_000_000 || r.TopLevel[0].Files != 2 {
		t.Fatalf("%+v", r.TopLevel)
	}
	if r.Files != 4 || r.Largest[0].Path != filepath.Join(root, "a", "x") {
		t.Fatalf("%+v", r)
	}
}
