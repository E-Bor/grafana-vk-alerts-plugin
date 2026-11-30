package plugin

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"io"
	"net/http"
	"strconv"
	"strings"
	"testing"
	"testing/synctest"
	"time"

	"github.com/grafana/grafana-plugin-sdk-go/backend"
)

const (
	testSecret = "fixture-hmac-secret"
	testToken  = "fixture-community-token"
	testAlert  = `{"orgId":12,"status":"resolved","title":"Диск","message":"Место снова есть","alerts":[]}`
	receipt    = `{"response":[{"peer_id":2000000001,"conversation_message_id":41,"message_id":0}]}`
)

type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(req *http.Request) (*http.Response, error) { return f(req) }

func testSettings() *backend.AppInstanceSettings {
	return &backend.AppInstanceSettings{
		JSONData:                json.RawMessage(`{"peerId":"2000000001"}`),
		DecryptedSecureJSONData: map[string]string{"vkToken": testToken, "hmacSecret": testSecret},
	}
}

func setup(t *testing.T, fn roundTripFunc) *App {
	t.Helper()
	app := New()
	app.http.Transport = fn
	t.Cleanup(app.http.CloseIdleConnections)
	return app
}

func webhook(body string, sent time.Time) *backend.CallResourceRequest {
	stamp := strconv.FormatInt(sent.Unix(), 10)
	digest := hmac.New(sha256.New, []byte(testSecret))
	io.WriteString(digest, stamp+":"+body)
	return &backend.CallResourceRequest{
		Method: http.MethodPost, Path: "webhook", Body: []byte(body),
		Headers:       http.Header{signatureHeader: {hex.EncodeToString(digest.Sum(nil))}, timestampHeader: {stamp}},
		PluginContext: backend.PluginContext{OrgID: 12, User: &backend.User{Role: "Viewer"}, AppInstanceSettings: testSettings()},
	}
}

func call(t *testing.T, app *App, req *backend.CallResourceRequest) *backend.CallResourceResponse {
	t.Helper()
	var response *backend.CallResourceResponse
	err := app.CallResource(t.Context(), req, backend.CallResourceResponseSenderFunc(func(resp *backend.CallResourceResponse) error {
		response = resp
		return nil
	}))
	if err != nil || response == nil {
		t.Fatalf("resource returned %v, response %v", err, response)
	}
	return response
}

func upstream(status int, body string) *http.Response {
	return &http.Response{StatusCode: status, Body: io.NopCloser(strings.NewReader(body)), Header: make(http.Header)}
}

func TestSignedWebhookRetriesWithSameID(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		var ids []string
		app := setup(t, func(req *http.Request) (*http.Response, error) {
			if req.Method != "POST" || req.URL.String() != vkAPIBase+"messages.send" || req.FormValue("access_token") != testToken ||
				req.FormValue("peer_ids") != "2000000001" || !strings.Contains(req.FormValue("message"), "Восстановление · Диск") {
				t.Fatal("incorrect VK request")
			}
			ids = append(ids, req.FormValue("random_id"))
			if len(ids) == 1 {
				return upstream(200, `{"error":{"error_code":6}}`), nil
			}
			return upstream(200, receipt), nil
		})
		sent := time.Now()
		for _, stamp := range []time.Time{sent, sent, sent.Add(time.Second)} {
			if resp := call(t, app, webhook(testAlert, stamp)); resp.Status != 200 {
				t.Fatalf("delivery %d %s", resp.Status, resp.Body)
			}
		}
		if len(ids) != 4 || ids[0] == "" || ids[0] == "0" || ids[0] != ids[1] || ids[0] != ids[2] || ids[2] == ids[3] {
			t.Errorf("IDs for retry, replay and later reminder: %v", ids)
		}
	})
}

func TestRejectedRequestNeverSends(t *testing.T) {
	app := setup(t, func(*http.Request) (*http.Response, error) {
		t.Fatal("unexpected VK request")
		return nil, nil
	})
	now := time.Now()
	tests := []struct {
		name   string
		status int
		change func(*backend.CallResourceRequest)
	}{
		{"unsigned", 403, func(r *backend.CallResourceRequest) { r.Headers = nil }},
		{"changed body", 403, func(r *backend.CallResourceRequest) { r.Body = append(r.Body, ' ') }},
		{"old signature", 403, func(r *backend.CallResourceRequest) { *r = *webhook(testAlert, now.Add(-6*time.Minute)) }},
		{"future signature", 403, func(r *backend.CallResourceRequest) { *r = *webhook(testAlert, now.Add(6*time.Minute)) }},
		{"wrong organization", 403, func(r *backend.CallResourceRequest) { r.PluginContext.OrgID++ }},
		{"unconfigured organization", 503, func(r *backend.CallResourceRequest) { r.PluginContext.AppInstanceSettings = nil }},
		{"out of range peer", 503, func(r *backend.CallResourceRequest) {
			r.PluginContext.AppInstanceSettings.JSONData = []byte(`{"peerId":"9223372036854775808"}`)
		}},
		{"large payload", 413, func(r *backend.CallResourceRequest) { r.Body = make([]byte, 1<<20+1) }},
		{"malformed", 400, func(r *backend.CallResourceRequest) { *r = *webhook("{", now) }},
		{"trailing JSON", 400, func(r *backend.CallResourceRequest) { *r = *webhook(testAlert+"{}", now) }},
		{"unknown status", 400, func(r *backend.CallResourceRequest) { *r = *webhook(`{"status":"unknown","title":"A"}`, now) }},
		{"empty alert", 400, func(r *backend.CallResourceRequest) { *r = *webhook(`{"status":"firing"}`, now) }},
		{"wrong method", 405, func(r *backend.CallResourceRequest) { r.Method = "GET" }},
		{"unknown path", 404, func(r *backend.CallResourceRequest) { r.Path = "other" }},
		{"viewer test", 403, func(r *backend.CallResourceRequest) { r.Path = "test" }},
		{"anonymous test", 403, func(r *backend.CallResourceRequest) { r.Path = "test"; r.PluginContext.User = nil }},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			req := webhook(testAlert, now)
			tc.change(req)
			if got := call(t, app, req); got.Status != tc.status {
				t.Errorf("got %d %s, want %d", got.Status, got.Body, tc.status)
			}
		})
	}
}

func TestSendFailure(t *testing.T) {
	for _, tc := range []struct {
		name       string
		status     int
		body       string
		retryAfter string
		attempts   int
		wantStatus int
	}{
		{"bad token", 200, `{"error":{"error_code":5,"error_msg":"fixture-community-token"}}`, "", 1, 422},
		{"per-peer failure", 200, `{"response":[{"peer_id":2000000001,"error":{"code":901}}]}`, "", 1, 422},
		{"redirect", 307, "", "", 1, 422},
		{"long retry-after", 429, "", "60", 1, 503},
		{"unavailable", 503, "", "", 3, 503},
		{"malformed response", 200, `{}`, "", 3, 503},
		{"wrong recipient", 200, `{"response":[{"peer_id":123,"message_id":3}]}`, "", 3, 503},
		{"missing receipt ID", 200, `{"response":[{"peer_id":2000000001}]}`, "", 3, 503},
		{"oversized response", 200, strings.Repeat(" ", 64<<10+1), "", 3, 503},
	} {
		t.Run(tc.name, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				var attempts int
				app := setup(t, func(*http.Request) (*http.Response, error) {
					attempts++
					res := upstream(tc.status, tc.body)
					res.Header.Set("Retry-After", tc.retryAfter)
					return res, nil
				})
				resp := call(t, app, webhook(testAlert, time.Now()))
				if resp.Status != tc.wantStatus || attempts != tc.attempts || strings.Contains(string(resp.Body), testToken) {
					t.Errorf("got HTTP %d in %d attempts, body %s", resp.Status, attempts, resp.Body)
				}
				if got := http.Header(resp.Headers).Get("Retry-After"); got != tc.retryAfter {
					t.Errorf("Retry-After = %q", got)
				}
			})
		})
	}
}

func TestCancellationEndsRetries(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	var attempts int
	app := setup(t, func(*http.Request) (*http.Response, error) {
		attempts++
		cancel()
		return nil, context.Canceled
	})
	dest, _ := app.destination(backend.PluginContext{AppInstanceSettings: testSettings()})
	if f := dest.vk.send(ctx, "test", 1, ""); f == nil || !f.temporary || attempts != 1 {
		t.Fatalf("cancelled delivery: %+v, attempts %d", f, attempts)
	}
}

func TestSuccessiveSettingsWithIdenticalTimestamp(t *testing.T) {
	var peers []string
	app := setup(t, func(req *http.Request) (*http.Response, error) {
		peer := req.FormValue("peer_ids")
		peers = append(peers, peer)
		return upstream(200, `{"response":[{"peer_id":`+peer+`,"message_id":1}]}`), nil
	})
	now := time.Now()
	req := webhook(testAlert, now)
	if res := call(t, app, req); res.Status != 200 {
		t.Fatal(res.Status)
	}
	settings := testSettings()
	settings.JSONData = []byte(`{"peerId":"2000000002"}`)
	settings.DecryptedSecureJSONData["hmacSecret"] = "rotated"
	req.PluginContext.AppInstanceSettings = settings
	if res := call(t, app, req); res.Status != 403 {
		t.Fatal("accepted the previous signing secret")
	}
	req.Path = "test"
	req.PluginContext.User.Role = "Admin"
	if res := call(t, app, req); res.Status != 200 || strings.Join(peers, ",") != "2000000001,2000000002" {
		t.Fatalf("new destination: HTTP %d, recipients %v", res.Status, peers)
	}
}

func TestStaleDecryptedSettingsFailClosed(t *testing.T) {
	app := setup(t, func(*http.Request) (*http.Response, error) {
		t.Fatal("a stale credential reached VK")
		return nil, nil
	})
	req := webhook(testAlert, time.Now())
	settings := req.PluginContext.AppInstanceSettings
	settings.JSONData = []byte(`{"peerId":"2000000001","secretRevision":"new"}`)
	settings.DecryptedSecureJSONData["secretRevision"] = "old"
	if resp := call(t, app, req); resp.Status != 503 {
		t.Fatalf("mismatched credentials got HTTP %d", resp.Status)
	}
	health, _ := app.CheckHealth(t.Context(), &backend.CheckHealthRequest{PluginContext: req.PluginContext})
	if health.Status != backend.HealthStatusError || !strings.Contains(string(health.JSONDetails), "staleSecrets") {
		t.Fatalf("missing cache refresh signal: %+v", health)
	}
	settings.DecryptedSecureJSONData["secretRevision"] = "new"
	health, _ = app.CheckHealth(t.Context(), &backend.CheckHealthRequest{PluginContext: req.PluginContext})
	if health.Status != backend.HealthStatusOk {
		t.Fatalf("matching credentials reported as stale: %+v", health)
	}
}
