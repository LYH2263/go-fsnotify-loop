
package watch

import (
	"path/filepath"
	"testing"
)

func TestNoSelfTrigger(t *testing.T) {
	dir := filepath.Clean("/data")
	log := filepath.Join(dir, "app.log")
	if ShouldNotify(dir, log, log) {
		t.Fatal("log write should be ignored")
	}
	if !ShouldNotify(dir, filepath.Join(dir, "in.txt"), log) {
		t.Fatal("other file should notify")
	}
}
