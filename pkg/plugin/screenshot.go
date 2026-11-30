package plugin

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"image"
	_ "image/jpeg"
	_ "image/png"
	"net"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/grafana/grafana-plugin-sdk-go/backend"
	"github.com/grafana/grafana-plugin-sdk-go/config"
)

const (
	imageLimit   = 5 << 20
	imageTimeout = 6 * time.Second
)

// Screenshots are best effort. Leave time and capacity for the alert itself.
func (a *App) screenshot(ctx context.Context, dest *destination, alerts []alert, orgID int64) string {
	source, err := imageSource(dest.imageBaseURL, alerts)
	if source != "" {
		var attachment string
		attachment, err = a.prepareScreenshot(ctx, &dest.vk, source)
		if err == nil {
			return attachment
		}
	}
	if err != nil {
		backend.Logger.Warn("VK screenshot skipped", "orgId", orgID, "reason", err.Error())
	}
	return ""
}

func (a *App) prepareScreenshot(ctx context.Context, vk *vkClient, source string) (string, error) {
	select {
	case a.imageSlots <- struct{}{}:
		defer func() { <-a.imageSlots }()
	default:
		return "", errors.New("Достигнут лимит одновременных загрузок изображений.")
	}
	deadline := time.Now().Add(imageTimeout)
	if parent, ok := ctx.Deadline(); ok && parent.Add(-requestTimeout).Before(deadline) {
		deadline = parent.Add(-requestTimeout)
	}
	ctx, cancel := context.WithDeadline(ctx, deadline)
	defer cancel()
	if ctx.Err() != nil {
		return "", errors.New("Недостаточно времени для загрузки изображения.")
	}
	picture, format, err := a.downloadImage(ctx, source)
	if err != nil {
		return "", err
	}
	return vk.uploadPhoto(ctx, picture, format)
}

// An omitted directory follows Grafana's root URL. An explicitly empty one disables photos.
func imageDirectory(override *string, grafana *config.GrafanaCfg) string {
	if override != nil {
		return strings.TrimSpace(*override)
	}
	if grafana == nil {
		grafana = config.NewGrafanaCfg(nil)
	}
	root, err := grafana.AppURL()
	if err != nil {
		return ""
	}
	u := parseImageURL(root)
	if u == nil || u.RawQuery != "" || u.ForceQuery {
		return ""
	}
	return u.JoinPath("public/img/attachments/").String()
}

func imageSource(baseURL string, alerts []alert) (string, error) {
	if baseURL == "" {
		return "", nil
	}
	base := parseImageURL(baseURL)
	if base == nil || base.RawQuery != "" || base.ForceQuery {
		return "", errors.New("Проверьте адрес хранилища изображений в настройках VK Alerts.")
	}
	directory := strings.TrimRight(base.Path, "/") + "/"
	var hasImage bool
	for _, a := range alerts {
		for _, source := range []string{a.ImageURL, a.Annotations["image_url"]} {
			if source == "" {
				continue
			}
			hasImage = true
			u := parseImageURL(source)
			if u != nil && u.Scheme == base.Scheme && strings.EqualFold(u.Host, base.Host) && strings.HasPrefix(u.Path, directory) {
				return source, nil
			}
		}
	}
	if hasImage {
		return "", errors.New("Адрес изображения вне настроенного хранилища.")
	}
	return "", nil
}

func parseImageURL(raw string) *url.URL {
	u, err := url.Parse(raw)
	if err != nil || u.Hostname() == "" || u.User != nil || u.Fragment != "" || strings.ContainsAny(u.Path, `\%`) {
		return nil
	}
	switch u.Scheme {
	case "https":
		u.Host = strings.TrimSuffix(u.Host, ":443")
	case "http":
		if !strings.EqualFold(u.Hostname(), "localhost") && !net.ParseIP(u.Hostname()).IsLoopback() {
			return nil
		}
		u.Host = strings.TrimSuffix(u.Host, ":80")
	default:
		return nil
	}
	for segment := range strings.SplitSeq(u.Path, "/") {
		if segment == "." || segment == ".." {
			return nil
		}
	}
	return u
}

func (a *App) downloadImage(ctx context.Context, source string) ([]byte, string, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, source, nil)
	if err != nil {
		return nil, "", errors.New("Некорректный адрес изображения.")
	}
	resp, err := a.http.Do(req)
	if err != nil {
		return nil, "", errors.New("Хранилище изображений недоступно.")
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, "", fmt.Errorf("Хранилище изображений вернуло HTTP %d.", resp.StatusCode)
	}
	if resp.ContentLength > imageLimit {
		return nil, "", errors.New("Изображение больше 5 МиБ.")
	}
	data, err := readBounded(resp.Body, imageLimit)
	if err != nil {
		return nil, "", errors.New("Не удалось скачать изображение в пределах 5 МиБ.")
	}
	_, format, err := image.DecodeConfig(bytes.NewReader(data))
	if err != nil || (format != "png" && format != "jpeg") {
		return nil, "", errors.New("Хранилище должно вернуть изображение PNG или JPEG.")
	}
	return data, format, nil
}
