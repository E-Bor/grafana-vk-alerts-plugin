package plugin

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"math/rand/v2"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
)

const (
	vkEndpoint      = "https://api.vk.com/method/messages.send"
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
	retryAfter time.Duration
}

func (v *vkClient) send(ctx context.Context, message string, id int32) *vkFailure {
	ctx, cancel := context.WithTimeout(ctx, deliveryTimeout)
	defer cancel()
	deadline, _ := ctx.Deadline()
	form := url.Values{
		"v":                {"5.199"},
		"access_token":     {v.token},
		"peer_ids":         {strconv.FormatInt(v.peerID, 10)},
		"random_id":        {strconv.FormatInt(int64(id), 10)},
		"message":          {message},
		"disable_mentions": {"1"},
	}.Encode()

	for attempt := 1; ; attempt++ {
		failure := v.attempt(ctx, form)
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

func (v *vkClient) attempt(ctx context.Context, form string) *vkFailure {
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, vkEndpoint, strings.NewReader(form))
	if err != nil {
		return &vkFailure{message: "Не удалось создать запрос VK."}
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	resp, err := v.http.Do(req)
	if err != nil {
		return &vkFailure{message: "Нет ответа от VK API. Проверьте соединение с api.vk.com.", temporary: true}
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return &vkFailure{
			message:    fmt.Sprintf("VK API вернул HTTP %d.", resp.StatusCode),
			temporary:  resp.StatusCode == 408 || resp.StatusCode == 429 || resp.StatusCode >= 500,
			retryAfter: retryAfter(resp.Header.Get("Retry-After")),
		}
	}
	const limit = 64 << 10
	body, err := io.ReadAll(io.LimitReader(resp.Body, limit+1))
	if err != nil || len(body) > limit {
		return &vkFailure{message: "Не удалось прочитать подтверждение VK.", temporary: true}
	}
	return v.checkResponse(body)
}

func (v *vkClient) checkResponse(body []byte) *vkFailure {
	var result struct {
		Error *struct {
			Code int `json:"error_code"`
		} `json:"error"`
		Response []struct {
			PeerID                int64 `json:"peer_id"`
			MessageID             int64 `json:"message_id"`
			ConversationMessageID int64 `json:"conversation_message_id"`
			Error                 *struct {
				Code int `json:"code"`
			} `json:"error"`
		} `json:"response"`
	}
	unconfirmed := &vkFailure{message: "VK не подтвердил доставку в настроенный диалог.", temporary: true}
	if err := json.Unmarshal(body, &result); err != nil {
		return unconfirmed
	}
	if result.Error != nil {
		return vkAPIError(result.Error.Code)
	}
	if len(result.Response) != 1 || result.Response[0].PeerID != v.peerID {
		return unconfirmed
	}
	receipt := result.Response[0]
	if receipt.Error != nil {
		return vkAPIError(receipt.Error.Code)
	}
	if receipt.MessageID <= 0 && receipt.ConversationMessageID <= 0 {
		return unconfirmed
	}
	return nil
}

func vkAPIError(code int) *vkFailure {
	message := fmt.Sprintf("VK API вернул ошибку %d.", code)
	switch code {
	case 1, 6, 9, 10, 29:
		return &vkFailure{message: message, temporary: true}
	case 5, 7, 27:
		message += " Проверьте токен сообщества и разрешение на отправку сообщений."
	case 15, 900, 901, 902, 917:
		message += " Проверьте peer_id и разрешение сообщества писать в этот диалог."
	}
	return &vkFailure{message: message}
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
