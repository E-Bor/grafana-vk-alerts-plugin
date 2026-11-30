package plugin

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math/rand/v2"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/grafana/grafana-plugin-sdk-go/backend"
)

const (
	vkAPIBase       = "https://api.vk.com/method/"
	vkResponseLimit = 64 << 10
	deliveryTimeout = 10 * time.Second
	maxAttempts     = 3
)

type vkClient struct {
	http   *http.Client
	token  string
	peerID int64
}

// Only locally constructed messages and numeric VK codes can reach logs or callers.
type vkFailure struct {
	message    string
	temporary  bool
	rejected   bool
	retryAfter time.Duration
}

func (v *vkClient) send(ctx context.Context, message string, id int32, attachment string) *vkFailure {
	ctx, cancel := context.WithTimeout(ctx, deliveryTimeout)
	defer cancel()
	deadline, _ := ctx.Deadline()
	form := url.Values{
		"peer_ids":         {strconv.FormatInt(v.peerID, 10)},
		"random_id":        {strconv.FormatInt(int64(id), 10)},
		"message":          {message},
		"disable_mentions": {"1"},
	}
	if attachment != "" {
		form.Set("attachment", attachment)
	}

	for attempt := 1; ; attempt++ {
		failure := v.attempt(ctx, form)
		if failure != nil && failure.rejected && form.Has("attachment") && ctx.Err() == nil {
			backend.Logger.Warn("VK screenshot skipped", "reason", failure.message)
			form.Del("attachment")
			failure = v.attempt(ctx, form)
		}
		if failure == nil || !failure.temporary || attempt == maxAttempts || ctx.Err() != nil {
			return failure
		}
		backoff := (250 * time.Millisecond) << (attempt - 1)
		delay := max(backoff+rand.N(backoff), failure.retryAfter)
		if delay >= time.Until(deadline) {
			return failure
		}
		select {
		case <-ctx.Done():
			return failure
		case <-time.After(delay):
		}
	}
}

func (v *vkClient) method(ctx context.Context, name string, form url.Values, response any) *vkFailure {
	form.Set("v", "5.199")
	form.Set("access_token", v.token)
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, vkAPIBase+name, strings.NewReader(form.Encode()))
	if err != nil {
		return &vkFailure{message: "Could not create the VK API request."}
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	resp, err := v.http.Do(req)
	if err != nil {
		return &vkFailure{message: "The VK API did not respond. Check the connection to api.vk.com.", temporary: true}
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return &vkFailure{
			message:    fmt.Sprintf("The VK API returned HTTP %d.", resp.StatusCode),
			temporary:  resp.StatusCode == 408 || resp.StatusCode == 429 || resp.StatusCode >= 500,
			retryAfter: retryAfter(resp.Header.Get("Retry-After")),
		}
	}
	var envelope struct {
		Error *struct {
			Code int `json:"error_code"`
		} `json:"error"`
		Response json.RawMessage `json:"response"`
	}
	body, err := readBounded(resp.Body, vkResponseLimit)
	if err != nil || json.Unmarshal(body, &envelope) != nil {
		return &vkFailure{message: "Could not read the VK API response.", temporary: true}
	}
	if envelope.Error != nil {
		return vkAPIError(envelope.Error.Code)
	}
	if err := json.Unmarshal(envelope.Response, response); err != nil {
		return &vkFailure{message: "The VK API returned an incomplete response.", temporary: true}
	}
	return nil
}

func (v *vkClient) attempt(ctx context.Context, form url.Values) *vkFailure {
	var receipts []struct {
		PeerID                int64 `json:"peer_id"`
		MessageID             int64 `json:"message_id"`
		ConversationMessageID int64 `json:"conversation_message_id"`
		Error                 *struct {
			Code int `json:"code"`
		} `json:"error"`
	}
	if failure := v.method(ctx, "messages.send", form, &receipts); failure != nil {
		return failure
	}
	unconfirmed := &vkFailure{message: "VK did not confirm delivery to the configured conversation.", temporary: true}
	if len(receipts) != 1 || receipts[0].PeerID != v.peerID {
		return unconfirmed
	}
	receipt := receipts[0]
	if receipt.Error != nil {
		return vkAPIError(receipt.Error.Code)
	}
	if receipt.MessageID <= 0 && receipt.ConversationMessageID <= 0 {
		return unconfirmed
	}
	return nil
}

func vkAPIError(code int) *vkFailure {
	message := fmt.Sprintf("The VK API returned error %d.", code)
	switch code {
	case 1, 6, 9, 10, 29:
		return &vkFailure{message: message, temporary: true}
	case 5, 7, 27:
		message += " Check the community access token and its Messages permission."
	case 15, 900, 901, 902, 917:
		message += " Check the peer_id and whether the community can send messages to this conversation."
	}
	return &vkFailure{message: message, rejected: true}
}

func readBounded(r io.Reader, limit int64) ([]byte, error) {
	data, err := io.ReadAll(io.LimitReader(r, limit+1))
	if int64(len(data)) > limit {
		return nil, errors.New("response exceeds the size limit")
	}
	return data, err
}

func retryAfter(value string) time.Duration {
	// Delay-seconds and HTTP dates are both valid. A day already exceeds the local retry budget.
	const maxDelay = 24 * time.Hour
	if seconds, err := strconv.ParseUint(value, 10, 64); err == nil {
		return time.Duration(min(seconds, uint64(maxDelay/time.Second))) * time.Second
	}
	if when, err := http.ParseTime(value); err == nil {
		return min(maxDelay, max(0, time.Until(when)))
	}
	return 0
}
