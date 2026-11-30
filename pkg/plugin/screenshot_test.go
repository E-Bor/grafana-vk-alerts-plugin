package plugin

import (
	"bytes"
	"encoding/json"
	"image"
	"image/jpeg"
	"image/png"
	"io"
	"net/http"
	"slices"
	"strings"
	"testing"
	"testing/synctest"
	"time"

	"github.com/grafana/grafana-plugin-sdk-go/backend"
	"github.com/grafana/grafana-plugin-sdk-go/config"
)

const (
	imageBase     = "https://charts.example.org/alerts/"
	imageLink     = imageBase + "load.png?sig=fixture-signature"
	uploadURL     = "https://upload.example.org/photo?ticket=fixture-ticket"
	uploadServer  = `{"response":{"upload_url":"` + uploadURL + `"}}`
	uploadReceipt = `{"server":0,"photo":"[{\"id\":7}]","hash":"fixture-hash"}`
	savedPhoto    = `{"response":[{"owner_id":-42,"id":17,"access_key":"fixture-key"}]}`
)

func pictureBytes(t *testing.T, format string) []byte {
	t.Helper()
	var buf bytes.Buffer
	pic := image.NewRGBA(image.Rect(0, 0, 8, 4))
	var err error
	if format == "jpeg" {
		err = jpeg.Encode(&buf, pic, nil)
	} else {
		err = png.Encode(&buf, pic)
	}
	if err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

func pictureWebhook(t *testing.T, status, base string, alerts ...alert) *backend.CallResourceRequest {
	t.Helper()
	body, err := json.Marshal(notification{OrgID: 12, Status: status, Title: "Нагрузка", Alerts: alerts})
	if err != nil {
		t.Fatal(err)
	}
	req := webhook(string(body), time.Now())
	settings, err := json.Marshal(map[string]string{"peerId": "2000000001", "imageBaseUrl": base})
	if err != nil {
		t.Fatal(err)
	}
	req.PluginContext.AppInstanceSettings.JSONData = settings
	return req
}

func TestConfiguredImageDirectory(t *testing.T) {
	const local = "http://localhost:3000"
	const subpath = "https://grafana.example.org/monitor"
	// Provisioning may omit imageBaseUrl. The UI saves null for automatic and "" for text only.
	for _, tc := range []struct {
		name, root, setting, want string
	}{
		{"new installation", local, "", local + "/public/img/attachments/"},
		{"saved automatic", subpath, "null", subpath + "/public/img/attachments/"},
		{"subpath with trailing slash", subpath + "/", "", subpath + "/public/img/attachments/"},
		{"existing text-only setting", local, `""`, ""},
		{"existing external storage", local, `"https://cdn.example.org/charts/"`, "https://cdn.example.org/charts/"},
		{"unavailable app URL", "", "", ""},
		{"unsafe HTTP origin", "http://grafana.example.org", "", ""},
		{"credentials in app URL", "https://user@grafana.example.org", "", ""},
		{"query in app URL", subpath + "?token=fixture", "", ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			data := map[string]any{"peerId": 17}
			if tc.setting != "" {
				data["imageBaseUrl"] = json.RawMessage(tc.setting)
			}
			settings := testSettings()
			var err error
			settings.JSONData, err = json.Marshal(data)
			if err != nil {
				t.Fatal(err)
			}
			dest, err := New().destination(backend.PluginContext{
				AppInstanceSettings: settings,
				GrafanaConfig:       config.NewGrafanaCfg(map[string]string{config.AppURL: tc.root}),
			})
			if err != nil || dest.imageBaseURL != tc.want {
				t.Fatalf("directory = %q, error = %v, want %q", dest.imageBaseURL, err, tc.want)
			}
		})
	}
	t.Run("SDK environment fallback", func(t *testing.T) {
		t.Setenv(config.AppURL, subpath)
		if got := imageDirectory(nil, nil); got != subpath+"/public/img/attachments/" {
			t.Fatalf("directory = %q", got)
		}
	})
}

func TestWebhookUsesGrafanaImageDirectory(t *testing.T) {
	const root = "https://grafana.example.org/monitor/"
	const path = "public/img/attachments/load.png"
	const other = "https://other.example.org/"
	const body = `{"status":"firing","externalURL":"` + other + `","alerts":[{"imageURL":"` + other + path + `"},{"imageURL":"` + root + path + `"}]}`

	picture := pictureBytes(t, "png")
	var attachment string
	app := setup(t, func(r *http.Request) (*http.Response, error) {
		switch r.URL.String() {
		case root + path:
			return upstream(200, string(picture)), nil
		case vkAPIBase + "photos.getMessagesUploadServer":
			return upstream(200, uploadServer), nil
		case uploadURL:
			return upstream(200, uploadReceipt), nil
		case vkAPIBase + "photos.saveMessagesPhoto":
			return upstream(200, savedPhoto), nil
		case vkAPIBase + "messages.send":
			attachment = r.PostFormValue("attachment")
			return upstream(200, receipt), nil
		default:
			t.Fatalf("unexpected request to %s", r.URL)
			return nil, nil
		}
	})
	req := webhook(body, time.Now())
	req.PluginContext.GrafanaConfig = config.NewGrafanaCfg(map[string]string{config.AppURL: root})
	if resp := call(t, app, req); resp.Status != 200 || attachment != "photo-42_17_fixture-key" {
		t.Fatalf("webhook returned %d, attachment %q", resp.Status, attachment)
	}
}

func TestImageDelivery(t *testing.T) {
	for _, tc := range []struct {
		name, status, format string
		rejectAttachment     bool
	}{
		{"native screenshot with retry", "firing", "png", false},
		{"annotation when resolved", "resolved", "jpeg", false},
		{"VK rejects attachment", "firing", "png", true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				picture := pictureBytes(t, tc.format)
				var steps, ids, attachments []string
				app := setup(t, func(r *http.Request) (*http.Response, error) {
					steps = append(steps, r.URL.Path)
					if r.Header.Get("Authorization") != "" || r.Header.Get("Cookie") != "" {
						t.Fatal("unexpected credentials on an outgoing request")
					}
					if r.URL.Host == "api.vk.com" && (r.Method != "POST" || r.PostFormValue("access_token") != testToken || r.PostFormValue("v") != "5.199") {
						t.Fatal("invalid VK method request")
					}
					switch r.URL.String() {
					case imageLink:
						if r.Method != "GET" || r.Body != nil {
							t.Fatal("invalid image request")
						}
						return upstream(200, string(picture)), nil
					case vkAPIBase + "photos.getMessagesUploadServer":
						if r.PostFormValue("peer_id") != "2000000001" {
							t.Fatal("upload server requested for a different peer")
						}
						return upstream(200, uploadServer), nil
					case uploadURL:
						if r.Method != "POST" {
							t.Fatal("invalid upload method")
						}
						reader, err := r.MultipartReader()
						if err != nil {
							t.Fatal(err)
						}
						part, err := reader.NextPart()
						if err != nil {
							t.Fatal(err)
						}
						data, err := io.ReadAll(part)
						if err != nil || part.FormName() != "photo" || part.FileName() != "panel."+tc.format || part.Header.Get("Content-Type") != "image/"+tc.format || !bytes.Equal(data, picture) {
							t.Fatal("unexpected multipart file")
						}
						if _, err := reader.NextPart(); err != io.EOF {
							t.Fatal("unexpected multipart fields")
						}
						return upstream(200, uploadReceipt), nil
					case vkAPIBase + "photos.saveMessagesPhoto":
						if r.PostFormValue("server") != "0" || r.PostFormValue("hash") != "fixture-hash" || r.PostFormValue("photo") != `[{"id":7}]` {
							t.Fatal("upload receipt changed")
						}
						return upstream(200, savedPhoto), nil
					case vkAPIBase + "messages.send":
						if !strings.Contains(r.PostFormValue("message"), "Нагрузка") || r.PostFormValue("peer_ids") != "2000000001" {
							t.Fatal("missing alert text or recipient")
						}
						ids = append(ids, r.PostFormValue("random_id"))
						attachments = append(attachments, r.PostFormValue("attachment"))
						if len(ids) == 1 {
							if tc.rejectAttachment {
								return upstream(200, `{"error":{"error_code":100}}`), nil
							}
							return upstream(503, ""), nil
						}
						return upstream(200, receipt), nil
					default:
						t.Fatalf("unexpected destination %s", r.URL.Host)
						return nil, nil
					}
				})
				a := alert{ImageURL: imageLink, Annotations: map[string]string{"image_url": imageBase + "other.jpg"}}
				if tc.status == "resolved" {
					a = alert{Annotations: map[string]string{"image_url": imageLink}}
				}
				req := pictureWebhook(t, tc.status, imageBase, alert{ImageURL: "https://other.example.org/a.png"}, a, a)
				req.Headers["Authorization"] = []string{"Bearer fixture-grafana-token"}
				req.Headers["Cookie"] = []string{"fixture-cookie"}
				if resp := call(t, app, req); resp.Status != 200 {
					t.Fatalf("webhook returned %d: %s", resp.Status, resp.Body)
				}
				wantSteps := []string{"/alerts/load.png", "/method/photos.getMessagesUploadServer", "/photo", "/method/photos.saveMessagesPhoto", "/method/messages.send", "/method/messages.send"}
				if !slices.Equal(steps, wantSteps) || len(ids) != 2 || ids[0] == "" || ids[0] != ids[1] {
					t.Fatalf("unexpected sequence %v or IDs %v", steps, ids)
				}
				want := "photo-42_17_fixture-key"
				if attachments[0] != want || (tc.rejectAttachment && attachments[1] != "") || (!tc.rejectAttachment && attachments[1] != want) {
					t.Fatalf("unexpected attachments %q", attachments)
				}
			})
		})
	}
}

func TestImageFailureDeliversText(t *testing.T) {
	picture := string(pictureBytes(t, "png"))
	for _, tc := range []struct {
		name, stop, body string
		status           int
	}{
		{"redirect to another host", "/alerts/load.png", "", 302},
		{"storage denied", "/alerts/load.png", "", 403},
		{"HTML instead of image", "/alerts/load.png", "<html>login</html>", 200},
		{"oversized download without Content-Length", "/alerts/load.png", strings.Repeat("x", imageLimit+1), 200},
		{"upload server denied", "/method/photos.getMessagesUploadServer", `{"error":{"error_code":7}}`, 200},
		{"insecure upload URL", "/method/photos.getMessagesUploadServer", `{"response":{"upload_url":"http://other.example.org/"}}`, 200},
		{"upload failed", "/photo", "", 503},
		{"invalid upload receipt", "/photo", `{"server":1,"photo":"[]","hash":"x"}`, 200},
		{"save failed", "/method/photos.saveMessagesPhoto", `{"response":[]}`, 200},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var sawFailure, sent bool
			app := setup(t, func(r *http.Request) (*http.Response, error) {
				if r.URL.Path == tc.stop {
					sawFailure = true
					resp := upstream(tc.status, tc.body)
					resp.ContentLength = -1
					if tc.status == 302 {
						resp.Header.Set("Location", "https://other.example.org/redirect")
					}
					return resp, nil
				}
				if r.URL.String() == vkAPIBase+"messages.send" {
					if sent || !sawFailure || r.PostFormValue("attachment") != "" || !strings.Contains(r.PostFormValue("message"), "Нагрузка") {
						t.Fatal("expected a single text-only alert after the failure")
					}
					sent = true
					return upstream(200, receipt), nil
				}
				if sawFailure {
					t.Fatal("unexpected request after image failure")
				}
				switch r.URL.String() {
				case imageLink:
					return upstream(200, picture), nil
				case vkAPIBase + "photos.getMessagesUploadServer":
					return upstream(200, uploadServer), nil
				case uploadURL:
					return upstream(200, uploadReceipt), nil
				default:
					t.Fatalf("unexpected request to %s", r.URL.Host)
					return nil, nil
				}
			})
			resp := call(t, app, pictureWebhook(t, "firing", imageBase, alert{ImageURL: imageLink}))
			if resp.Status != 200 || !sent {
				t.Fatalf("text delivery returned %d", resp.Status)
			}
		})
	}
}

func TestImageSource(t *testing.T) {
	for _, tc := range []struct {
		base, source string
		want         bool
	}{
		{"", imageLink, false},
		{imageBase, "", false},
		{imageBase, imageLink, true},
		{"https://CHARTS.example.org:443/alerts", imageLink, true},
		{imageBase, "https://charts.example.org/alerts-archive/chart.png", false},
		{imageBase, "https://charts.example.org/alerts/%2e%2e/secret.png", false},
		{imageBase, "https://charts.example.org/alerts/%252e%252e/secret.png", false},
		{imageBase, "https://charts.example.org.evil.test/alerts/chart.png", false},
		{imageBase, "https://charts.example.org:4430/alerts/chart.png", false},
		{imageBase, "https://user:pass@charts.example.org/alerts/chart.png", false},
		{imageBase, "http://charts.example.org/alerts/chart.png", false},
		{imageBase, "file:///var/data/panel.png", false},
		{"http://localhost:3000/public/img/attachments/", "http://localhost:3000/public/img/attachments/a.png", true},
		{"http://127.0.0.1:3000", "http://127.0.0.1:3000/chart.png", true},
		{"http://169.254.169.254", "http://169.254.169.254/chart.png", false},
		{imageBase + "?sign=key", imageLink, false},
	} {
		got, _ := imageSource(tc.base, []alert{{ImageURL: tc.source}})
		if (got != "") != tc.want {
			t.Errorf("base %q source %q: got %q", tc.base, tc.source, got)
		}
	}
}

func TestImageTimeoutPreservesTextDelivery(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		picture := string(pictureBytes(t, "png"))
		started := time.Now()
		var sent bool
		app := setup(t, func(r *http.Request) (*http.Response, error) {
			switch r.URL.String() {
			case imageLink:
				time.Sleep(2 * time.Second)
				return upstream(200, picture), nil
			case vkAPIBase + "photos.getMessagesUploadServer":
				time.Sleep(2 * time.Second)
				return upstream(200, uploadServer), nil
			case uploadURL:
				<-r.Context().Done()
				return nil, r.Context().Err()
			case vkAPIBase + "messages.send":
				if r.Context().Err() != nil || r.PostFormValue("attachment") != "" {
					t.Fatal("screenshot deadline affected text delivery")
				}
				sent = true
				return upstream(200, receipt), nil
			default:
				t.Fatalf("unexpected request to %s", r.URL.Host)
				return nil, nil
			}
		})
		resp := call(t, app, pictureWebhook(t, "firing", imageBase, alert{ImageURL: imageLink}))
		if resp.Status != 200 || !sent || time.Since(started) != imageTimeout {
			t.Fatalf("text delivery after screenshot timeout: status %d, elapsed %s", resp.Status, time.Since(started))
		}
	})
}

func TestUnauthenticatedImageNeverFetched(t *testing.T) {
	app := setup(t, func(*http.Request) (*http.Response, error) { t.Fatal("unexpected outgoing request"); return nil, nil })
	req := pictureWebhook(t, "firing", imageBase, alert{ImageURL: imageLink})
	req.PluginContext.OrgID++
	if resp := call(t, app, req); resp.Status != 403 {
		t.Fatal(resp.Status)
	}
	req.PluginContext.OrgID--
	req.Headers = nil
	if resp := call(t, app, req); resp.Status != 403 {
		t.Fatal(resp.Status)
	}
}
