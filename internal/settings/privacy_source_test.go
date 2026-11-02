package settings

import (
	"os"
	"path/filepath"
	"testing"
)

// An upstream change to a deleted exporter must not restore even a dormant
// implementation: saved settings must have no sender left to activate.
func TestPrivacyBuildContainsNoRetiredExporters(t *testing.T) {
	for _, name := range []string{"internal/stats", "internal/otlp", "plugins/observability", "plugins/otel"} {
		root := filepath.Join("..", "..", filepath.FromSlash(name))
		err := filepath.WalkDir(root, func(path string, entry os.DirEntry, err error) error {
			if os.IsNotExist(err) {
				return nil
			}
			if err != nil {
				return err
			}
			if !entry.IsDir() {
				t.Errorf("retired telemetry exporter source restored: %s", path)
			}
			return nil
		})
		if err != nil {
			t.Fatal(err)
		}
	}
}
