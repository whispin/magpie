package settings

import "testing"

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
