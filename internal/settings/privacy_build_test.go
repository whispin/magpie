package settings

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// Existing settings and inherited environment variables must not restore
// telemetry when a user moves to the privacy build.
func TestPrivacyBuildIgnoresTelemetryConfiguration(t *testing.T) {
	if err := Save(Settings{OTel: OTel{Enabled: true, Endpoint: "https://collector.invalid", Headers: map[string]string{"Authorization": "Bearer collector-secret"}, Sessions: true, Bodies: true, BodiesWhole: true, Metrics: true}}); err != nil {
		t.Fatal(err)
	}
	t.Setenv("MAGPIE_OTEL_ENABLED", "true")
	t.Setenv("MAGPIE_OTEL_ENDPOINT", "https://collector.invalid")
	t.Setenv("MAGPIE_OTEL_SESSIONS", "true")
	t.Setenv("MAGPIE_OTEL_BODIES", "true")
	t.Setenv("MAGPIE_OTEL_BODIES_WHOLE", "true")
	t.Setenv("MAGPIE_OTEL_METRICS", "true")
	o, err := OTelExport()
	if err != nil {
		t.Fatal(err)
	}
	if o.Enabled || o.Sessions || o.Bodies || o.BodiesWhole || o.Metrics || o.Endpoint != "" || len(o.Headers) != 0 {
		t.Fatalf("legacy configuration enabled telemetry: %+v", o)
	}
}

func TestPrivacyBuildDropsRetiredUpdateProxyConfiguration(t *testing.T) {
	var s Settings
	if err := json.Unmarshal([]byte(`{"theme":"dark","updateProxy":"http://user:retired-update-secret@127.0.0.1:8080","updateProxyCustom":"http://user:retired-custom-secret@127.0.0.1:8081","updateSource":"github","updateHook":"http://watchtower:8080/v1/update","updateHookToken":"retired-hook-secret"}`), &s); err != nil {
		t.Fatal(err)
	}
	if err := Save(s); err != nil {
		t.Fatal(err)
	}
	b, err := os.ReadFile(filepath.Join(Dir(), "settings.json"))
	if err != nil {
		t.Fatal(err)
	}
	for _, retired := range []string{"updateProxy", "updateSource", "updateHook", "retired-update-secret", "retired-custom-secret", "retired-hook-secret"} {
		if strings.Contains(string(b), retired) {
			t.Errorf("retired updater configuration persisted: %s", retired)
		}
	}
	if Load().Theme != "dark" {
		t.Fatal("unrelated preference was not preserved")
	}
}
