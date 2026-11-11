package settings

import (
	"fmt"
	"net/url"
	"strings"

	"github.com/yetone/magpie/internal/lazyre"
)

// OTel is the optional OTLP/HTTP metadata export. Endpoint is the base URL,
// including /api/public/otel for Langfuse; signals append /v1/traces or metrics.
type OTel struct {
	Enabled  bool              `json:"enabled,omitempty"`
	Endpoint string            `json:"endpoint,omitempty"`
	Headers  map[string]string `json:"headers,omitempty"`
	Metrics  bool              `json:"metrics,omitempty"`
	// Sessions follows newly recorded local Codex and Pi interactions.
	Sessions bool `json:"sessions,omitempty"`
	// Bodies adds each call's request and reply, as the gateway captured
	// them (secrets masked, cut at 256 KiB), to its span as Langfuse's
	// observation input and output (#538); off, only metadata leaves
	Bodies bool `json:"bodies,omitempty"`
	// BodiesWhole keeps those bodies entire, not cut at 256 KiB: the reply
	// is written to a temporary file as it streams and read back for the
	// export, so a long prompt or reply reaches the trace whole. Only
	// meaningful with Bodies on
	BodiesWhole bool `json:"bodiesWhole,omitempty"`
}

var otelHeaderName = lazyre.New("^[!#$%&'*+.^_`|~0-9A-Za-z-]+$")

func (o OTel) Check() error {
	if o.Enabled && o.Endpoint == "" {
		return fmt.Errorf("OTLP endpoint is required when export is enabled")
	}
	if o.Endpoint != "" {
		u, err := url.Parse(o.Endpoint)
		if err != nil || u.Hostname() == "" || (u.Scheme != "http" && u.Scheme != "https") || u.User != nil || u.RawQuery != "" || u.Fragment != "" {
			return fmt.Errorf("OTLP endpoint must be an http or https base URL without credentials, query or fragment")
		}
	}
	for k, v := range o.Headers {
		if !otelHeaderName.MatchString(k) || strings.EqualFold(k, "Content-Type") || strings.EqualFold(k, "Content-Length") || strings.EqualFold(k, "Host") {
			return fmt.Errorf("invalid OTLP header %q", k)
		}
		for _, c := range v {
			if c < 32 && c != '\t' || c == 127 {
				return fmt.Errorf("invalid OTLP header value for %q", k)
			}
		}
	}
	return nil
}

// OTelExport keeps compatibility with older settings readers. This build
// contains no telemetry exporter; saved values and environment overrides
// cannot activate one.
func OTelExport() (OTel, error) { return OTel{}, nil }
