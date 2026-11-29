package bench

import (
	"context"
	"os"
	"path/filepath"
	"testing"
)

func TestRun(t *testing.T) {
	if testing.Short() {
		t.Skip()
	}
	dir := t.TempDir()
	r, err := Run(context.Background(), dir, 64)
	if err != nil {
		t.Fatal(err)
	}
	if r.SeqReadMBs <= 0 || r.SeqWriteMBs <= 0 || r.RandReadIOPS <= 0 || r.RandWriteIOPS <= 0 {
		t.Fatalf("%+v", r)
	}
	if m, _ := filepath.Glob(filepath.Join(dir, "*.tmp")); len(m) != 0 {
		t.Fatal("fichier de test non supprimé")
	}
	_ = os.Remove(dir)
}
