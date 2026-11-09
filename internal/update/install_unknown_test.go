package update

import (
	"io/fs"
	"os"
	"path/filepath"
	"testing"
)

// denyStat has statPath answer "permission denied" for the paths given,
// as Windows does for a folder the user may not look into, and a share
// that doesn't answer does in its own words: they are there, but Stat
// can't say so.
func denyStat(t *testing.T, paths ...string) {
	t.Helper()
	was := statPath
	t.Cleanup(func() { statPath = was })
	statPath = func(p string) (fs.FileInfo, error) {
		for _, d := range paths {
			if samePath(p, d) {
				return nil, &fs.PathError{Op: "stat", Path: p, Err: fs.ErrPermission}
			}
		}
		return os.Stat(p)
	}
}

func TestPresent(t *testing.T) {
	tmp := t.TempDir()
	if ok, err := present(tmp); !ok || err != nil {
		t.Fatalf("present(there) = %v, %v", ok, err)
	}
	if ok, err := present(filepath.Join(tmp, "no")); ok || err != nil {
		t.Fatalf("present(missing) = %v, %v", ok, err)
	}
	denyStat(t, tmp)
	if ok, err := present(tmp); ok || err == nil {
		t.Fatalf("present(unknown) = %v, %v", ok, err)
	}
}
