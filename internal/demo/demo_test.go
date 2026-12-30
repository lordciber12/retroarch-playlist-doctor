package demo

import (
	"os"
	"path/filepath"
	"testing"
)

func TestGenerateOnlyEmptyFiles(t *testing.T) {
	out := filepath.Join(t.TempDir(), "d")
	root, err := Generate(out)
	if err != nil {
		t.Fatal(err)
	}
	n := 0
	filepath.Walk(root, func(p string, i os.FileInfo, err error) error {
		ext := filepath.Ext(p)
		if err == nil && !i.IsDir() && i.Size() > 0 && ext != ".lpl" && filepath.Base(p) != "retroarch.cfg" {
			t.Errorf("non-empty dummy file %s", p)
		}
		if err == nil && !i.IsDir() {
			n++
		}
		return nil
	})
	if n < 10 {
		t.Errorf("only %d files generated", n)
	}
	if _, err := Generate(out); err == nil {
		t.Error("must refuse a non-empty directory")
	}
}
