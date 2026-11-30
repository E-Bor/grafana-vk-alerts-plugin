package plugin

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"math"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"
)

const (
	signatureHeader = "X-Grafana-Alerting-Signature"
	timestampHeader = "X-Grafana-Alerting-Timestamp"
	messageLimit    = 4096 // UTF-8 bytes, including the link and truncation notice.
)

func verifySignature(headers http.Header, body []byte, secret string, now time.Time) ([]byte, bool) {
	timestamp := headers.Get(timestampHeader)
	seconds, err := strconv.ParseInt(timestamp, 10, 64)
	if err != nil || seconds < now.Add(-5*time.Minute).Unix() || seconds > now.Add(5*time.Minute).Unix() {
		return nil, false
	}
	signature, err := hex.DecodeString(headers.Get(signatureHeader))
	if err != nil || len(signature) != sha256.Size {
		return nil, false
	}
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write([]byte(timestamp + ":"))
	mac.Write(body)
	digest := mac.Sum(nil)
	return digest, hmac.Equal(digest, signature)
}

// VK treats zero as disabling duplicate suppression.
func randomID(seed []byte) int32 {
	return max(1, int32(binary.BigEndian.Uint32(seed)&math.MaxInt32))
}

type notification struct {
	OrgID           int64   `json:"orgId"`
	Status          string  `json:"status"`
	Title           string  `json:"title"`
	Message         string  `json:"message"`
	ExternalURL     string  `json:"externalURL"`
	Alerts          []alert `json:"alerts"`
	TruncatedAlerts int     `json:"truncatedAlerts"`
}

type alert struct {
	Status       string            `json:"status"`
	Labels       map[string]string `json:"labels"`
	Annotations  map[string]string `json:"annotations"`
	GeneratorURL string            `json:"generatorURL"`
	ImageURL     string            `json:"imageURL"`
}

func (n notification) valid() bool {
	return (n.Status == "firing" || n.Status == "resolved") && n.TruncatedAlerts >= 0 &&
		(len(n.Alerts) > 0 || strings.TrimSpace(n.Message) != "" || strings.TrimSpace(n.Title) != "")
}

func (n notification) format() string {
	status := "🔴 Срабатывание"
	if n.Status == "resolved" {
		status = "🟢 Восстановление"
	}
	var text strings.Builder
	text.WriteString(status)
	if title := strings.TrimSpace(n.Title); title != "" {
		text.WriteString(" · " + title)
	}
	if message := strings.TrimSpace(n.Message); message != "" {
		text.WriteString("\n\n" + message)
	} else {
		for _, a := range n.Alerts {
			name := a.Labels["alertname"]
			if name == "" {
				name = "Алерт"
			}
			text.WriteString("\n" + a.Status + " · " + name)
			if instance := a.Labels["instance"]; instance != "" {
				text.WriteString(" (" + instance + ")")
			}
			summary := a.Annotations["summary"]
			if summary == "" {
				summary = a.Annotations["description"]
			}
			if summary != "" {
				text.WriteString(" — " + summary)
			}
		}
	}
	var footer string
	if n.TruncatedAlerts > 0 {
		footer = "\nЗа пределами Max Alerts: " + strconv.Itoa(n.TruncatedAlerts)
	}
	link := n.ExternalURL
	if len(n.Alerts) == 1 && validLink(n.Alerts[0].GeneratorURL) {
		link = n.Alerts[0].GeneratorURL
	}
	if validLink(link) {
		footer += "\n" + link
	}
	body := text.String()
	if len(body)+len(footer) > messageLimit {
		const notice = "\n… Текст сокращён."
		end := messageLimit - len(notice) - len(footer)
		for !utf8.RuneStart(body[end]) {
			end--
		}
		body = body[:end] + notice
	}
	return body + footer
}

func validLink(link string) bool {
	if len(link) == 0 || len(link) > 1024 {
		return false
	}
	u, err := url.ParseRequestURI(link)
	return err == nil && u.Host != "" && u.User == nil && (u.Scheme == "https" || u.Scheme == "http")
}
