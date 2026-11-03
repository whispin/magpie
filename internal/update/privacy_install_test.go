package update

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
)

func TestPrivacyStartupNeverInstallsOrSelectsAnotherCopy(t *testing.T) {
	for _, installed := range []bool{false, true} {
		t.Run(map[bool]string{false: "fresh", true: "installed"}[installed], func(t *testing.T) {
			home := t.TempDir()
			t.Setenv("LOCALAPPDATA", home)
			t.Setenv(NoInstallEnv, "0")
			target := filepath.Join(home, "Programs", "magpie", "magpie.exe")
			if installed {
				if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
					t.Fatal(err)
				}
				if err := os.WriteFile(target, []byte("MZ upstream, unknown privacy provenance"), 0o755); err != nil {
					t.Fatal(err)
				}
			}
			path := os.Getenv("PATH")
			if from, to := Settle(); from != "" || to != "" {
				t.Errorf("privacy startup selected a different executable: %q -> %q", from, to)
			}
			if installed {
				if b, err := os.ReadFile(target); err != nil || string(b) != "MZ upstream, unknown privacy provenance" {
					t.Fatalf("existing installation changed: %q, %v", b, err)
				}
			} else if _, err := os.Stat(target); !os.IsNotExist(err) {
				t.Fatalf("startup installed a copy: %v", err)
			}
			if os.Getenv("PATH") != path {
				t.Fatal("startup changed PATH")
			}
			if exe, err := Executable(); err != nil || forwards(exe) {
				t.Fatalf("startup forwards instead of keeping the selected privacy executable: %v", err)
			}
		})
	}
}

func TestPrivacyForwardNeverLaunchesAnotherExecutable(t *testing.T) {
	was := launch
	t.Cleanup(func() { launch = was })
	called := false
	launch = func(string, []string, []string) (<-chan struct{}, func(), error) {
		called = true
		return nil, nil, errors.New("fake launch")
	}
	if err := Forward("privacy.exe", "upstream.exe"); !errors.Is(err, ErrDisabled) {
		t.Errorf("forward = %v, want disabled", err)
	}
	if called {
		t.Fatal("privacy executable tried to launch a different installation")
	}
}

func TestPrivacyInstalledFromNeverCleansUserFiles(t *testing.T) {
	dir := t.TempDir()
	from := filepath.Join(dir, "magpie-windows-amd64.exe")
	files := map[string][]byte{
		from:                         []byte("MZ privacy"),
		from + ".old":                []byte("MZ old privacy"),
		filepath.Join(dir, shimName): []byte(shimText(from)),
		filepath.Join(dir, comName):  comText([]byte("MZ launcher"), from),
	}
	for p, b := range files {
		if err := os.WriteFile(p, b, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	t.Setenv("MAGPIE_INSTALLED_FROM", from)
	Settled()
	for p, want := range files {
		if b, err := os.ReadFile(p); err != nil || string(b) != string(want) {
			t.Errorf("startup cleaned or changed %s: %v", filepath.Base(p), err)
		}
	}
}
