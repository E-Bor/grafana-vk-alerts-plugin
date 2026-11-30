package plugin

import (
	"strings"
	"testing"
	"unicode/utf8"
)

func TestFormatGroupAndTruncation(t *testing.T) {
	n := notification{
		Status: "firing", TruncatedAlerts: 7, ExternalURL: "https://grafana.example.org/",
		Alerts: []alert{
			{Status: "firing", Labels: map[string]string{"alertname": "Диск", "instance": "db01"}, Annotations: map[string]string{"summary": "Осталось 5%"}},
			{Status: "resolved", Labels: map[string]string{"alertname": "CPU"}},
		},
	}
	got := n.format()
	for _, part := range []string{"Срабатывание", "firing · Диск (db01) — Осталось 5%", "resolved · CPU", "Max Alerts: 7", n.ExternalURL} {
		if !strings.Contains(got, part) {
			t.Errorf("missing %q in %q", part, got)
		}
	}
	n.Message = strings.Repeat("🔥место ", 4000)
	n.Alerts = []alert{{GeneratorURL: "https://grafana.example.org/alerting/rule/view"}}
	got = n.format()
	if len(got) > messageLimit || !utf8.ValidString(got) || !strings.Contains(got, "Текст сокращён.") ||
		!strings.HasSuffix(got, "Max Alerts: 7\n"+n.Alerts[0].GeneratorURL) {
		t.Fatal("truncation lost a status, link or UTF-8 boundary")
	}
}
