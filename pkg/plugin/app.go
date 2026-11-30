package plugin

import (
	"context"
	"crypto/rand"
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/grafana/grafana-plugin-sdk-go/backend"
)

var (
	_                  backend.CallResourceHandler = (*App)(nil)
	_                  backend.CheckHealthHandler  = (*App)(nil)
	errSettingsMissing                             = errors.New("Complete the VK Alerts settings.")
	errSecretsPending                              = errors.New("Grafana is updating the VK Alerts credentials.")
)

const requestTimeout = 3 * time.Second

type App struct {
	http       *http.Client
	imageSlots chan struct{}
}

type destination struct {
	imageBaseURL string
	vk           vkClient
	hmacSecret   string
	revision     string
}

func New() *App {
	return &App{imageSlots: make(chan struct{}, 4), http: &http.Client{
		Timeout: requestTimeout,
		CheckRedirect: func(*http.Request, []*http.Request) error {
			return http.ErrUseLastResponse
		},
	}}
}

// Read Grafana's organization-scoped snapshot on every call. Distinct settings
// updates can carry the same Updated timestamp, including secret rotations.
func (a *App) destination(pc backend.PluginContext) (destination, error) {
	settings := pc.AppInstanceSettings
	var config struct {
		PeerID         json.Number `json:"peerId"`
		ImageBaseURL   *string     `json:"imageBaseUrl"`
		SecretRevision string      `json:"secretRevision"`
	}
	if settings == nil || json.Unmarshal(settings.JSONData, &config) != nil {
		return destination{}, errSettingsMissing
	}
	if config.SecretRevision != "" && config.SecretRevision != settings.DecryptedSecureJSONData["secretRevision"] {
		return destination{}, errSecretsPending
	}
	peerID, err := config.PeerID.Int64()
	token := strings.TrimSpace(settings.DecryptedSecureJSONData["vkToken"])
	secret := settings.DecryptedSecureJSONData["hmacSecret"]
	if err != nil || peerID == 0 || token == "" || strings.TrimSpace(secret) == "" {
		return destination{}, errSettingsMissing
	}
	return destination{
		vk: vkClient{http: a.http, token: token, peerID: peerID}, hmacSecret: secret, revision: config.SecretRevision,
		imageBaseURL: imageDirectory(config.ImageBaseURL, pc.GrafanaConfig),
	}, nil
}

func (a *App) CheckHealth(_ context.Context, req *backend.CheckHealthRequest) (*backend.CheckHealthResult, error) {
	dest, err := a.destination(req.PluginContext)
	if err != nil {
		result := &backend.CheckHealthResult{Status: backend.HealthStatusError, Message: err.Error()}
		if err == errSecretsPending {
			result.JSONDetails = []byte(`{"reason":"staleSecrets"}`)
		}
		return result, nil
	}
	details, _ := json.Marshal(map[string]string{"revision": dest.revision})
	return &backend.CheckHealthResult{Status: backend.HealthStatusOk, Message: "All required VK Alerts settings are present.", JSONDetails: details}, nil
}

func (a *App) CallResource(ctx context.Context, req *backend.CallResourceRequest, sender backend.CallResourceResponseSender) error {
	path := strings.TrimPrefix(req.Path, "/")
	switch {
	case path != "webhook" && path != "test":
		return sender.Send(reply(http.StatusNotFound, "Resource not found."))
	case req.Method != http.MethodPost:
		resp := reply(http.StatusMethodNotAllowed, "Use the POST method.")
		resp.Headers["Allow"] = []string{"POST"}
		return sender.Send(resp)
	case path == "test" && (req.PluginContext.User == nil || req.PluginContext.User.Role != "Admin"):
		return sender.Send(reply(http.StatusForbidden, "Only an organization administrator can send a test message."))
	}
	dest, err := a.destination(req.PluginContext)
	if err != nil {
		return sender.Send(reply(http.StatusServiceUnavailable, err.Error()))
	}

	var message, attachment string
	var id int32
	if path == "webhook" {
		if len(req.Body) > 1<<20 {
			return sender.Send(reply(http.StatusRequestEntityTooLarge, "Reduce Max Alerts in the webhook settings."))
		}
		digest, ok := verifySignature(req.GetHTTPHeaders(), req.Body, dest.hmacSecret, time.Now())
		if !ok {
			return sender.Send(reply(http.StatusForbidden, "Check the HMAC secret, the timestamp header and the Grafana server clock."))
		}
		var payload notification
		if err := json.Unmarshal(req.Body, &payload); err != nil || !payload.valid() {
			return sender.Send(reply(http.StatusBadRequest, "Use the default Grafana webhook payload with a firing or resolved status."))
		}
		if payload.OrgID != 0 && payload.OrgID != req.PluginContext.OrgID {
			return sender.Send(reply(http.StatusForbidden, "The webhook and plugin must belong to the same Grafana organization."))
		}
		message, id = payload.format(), randomID(digest)
		attachment = a.screenshot(ctx, &dest, payload.Alerts, req.PluginContext.OrgID)
	} else {
		var seed [4]byte
		rand.Read(seed[:])
		message, id = "This is a test from VK Alerts. Grafana can send messages to this conversation.", randomID(seed[:])
	}

	if failure := dest.vk.send(ctx, message, id, attachment); failure != nil {
		backend.Logger.Warn("VK delivery failed", "orgId", req.PluginContext.OrgID, "reason", failure.message)
		status := http.StatusUnprocessableEntity
		if failure.temporary {
			status = http.StatusServiceUnavailable
		}
		resp := reply(status, failure.message)
		if failure.retryAfter > 0 {
			seconds := (failure.retryAfter + time.Second - 1) / time.Second
			resp.Headers["Retry-After"] = []string{strconv.FormatInt(int64(seconds), 10)}
		}
		return sender.Send(resp)
	}
	return sender.Send(reply(http.StatusOK, "VK accepted the message."))
}

func reply(status int, message string) *backend.CallResourceResponse {
	body, _ := json.Marshal(map[string]string{"message": message})
	return &backend.CallResourceResponse{
		Status: status, Body: body,
		Headers: http.Header{"Content-Type": {"application/json; charset=utf-8"}, "Cache-Control": {"no-store"}},
	}
}
