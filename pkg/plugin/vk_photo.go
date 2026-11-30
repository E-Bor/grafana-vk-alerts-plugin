package plugin

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"mime/multipart"
	"net/http"
	"net/textproto"
	"net/url"
	"strconv"
)

func (v *vkClient) uploadPhoto(ctx context.Context, picture []byte, format string) (string, error) {
	var server struct {
		UploadURL string `json:"upload_url"`
	}
	peer := strconv.FormatInt(v.peerID, 10)
	if failure := v.method(ctx, "photos.getMessagesUploadServer", url.Values{"peer_id": {peer}}, &server); failure != nil {
		return "", fmt.Errorf("photos.getMessagesUploadServer: %s", failure.message)
	}
	// Only the authenticated VK API supplies this URL. It receives the file, without API credentials.
	u, err := url.Parse(server.UploadURL)
	if err != nil || u.Scheme != "https" || u.Hostname() == "" || u.User != nil || u.Fragment != "" {
		return "", errors.New("VK вернул некорректный адрес загрузки фото.")
	}
	form, err := v.postPhoto(ctx, server.UploadURL, picture, format)
	if err != nil {
		return "", err
	}
	var photos []struct {
		ID        int64  `json:"id"`
		OwnerID   int64  `json:"owner_id"`
		AccessKey string `json:"access_key"`
	}
	if failure := v.method(ctx, "photos.saveMessagesPhoto", form, &photos); failure != nil {
		return "", fmt.Errorf("photos.saveMessagesPhoto: %s", failure.message)
	}
	if len(photos) != 1 || photos[0].ID <= 0 || photos[0].OwnerID == 0 {
		return "", errors.New("VK не подтвердил сохранение фото.")
	}
	photo := photos[0]
	attachment := fmt.Sprintf("photo%d_%d", photo.OwnerID, photo.ID)
	if photo.AccessKey != "" {
		attachment += "_" + photo.AccessKey
	}
	return attachment, nil
}

func (v *vkClient) postPhoto(ctx context.Context, uploadURL string, picture []byte, format string) (url.Values, error) {
	var body bytes.Buffer
	writer := multipart.NewWriter(&body)
	part, err := writer.CreatePart(textproto.MIMEHeader{
		"Content-Disposition": {multipart.FileContentDisposition("photo", "panel."+format)},
		"Content-Type":        {"image/" + format},
	})
	if err != nil {
		return nil, err
	}
	if _, err := part.Write(picture); err != nil {
		return nil, err
	}
	if err := writer.Close(); err != nil {
		return nil, err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, uploadURL, &body)
	if err != nil {
		return nil, errors.New("Некорректный адрес загрузки фото VK.")
	}
	req.Header.Set("Content-Type", writer.FormDataContentType())
	resp, err := v.http.Do(req)
	if err != nil {
		return nil, errors.New("Сервер загрузки фото VK недоступен.")
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("Сервер загрузки фото VK вернул HTTP %d.", resp.StatusCode)
	}
	var uploaded struct {
		Server json.Number `json:"server"`
		Photo  string      `json:"photo"`
		Hash   string      `json:"hash"`
	}
	data, err := readBounded(resp.Body, vkResponseLimit)
	if err != nil || json.Unmarshal(data, &uploaded) != nil {
		return nil, errors.New("Не удалось прочитать ответ сервера загрузки фото VK.")
	}
	if uploaded.Server == "" || uploaded.Photo == "" || uploaded.Photo == "[]" || uploaded.Hash == "" {
		return nil, errors.New("VK не подтвердил загрузку файла.")
	}
	return url.Values{"server": {uploaded.Server.String()}, "photo": {uploaded.Photo}, "hash": {uploaded.Hash}}, nil
}
