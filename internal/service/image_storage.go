package service

import (
	"context"
	"encoding/base64"
	"fmt"
	"io"
	"mime"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"time"

	"newapi-image-task-go/internal/model"
	"newapi-image-task-go/internal/util"
)

type LocalImageStorage struct {
	dir        string
	httpClient *http.Client
}

func NewLocalImageStorage(dir string, timeout time.Duration) *LocalImageStorage {
	return &LocalImageStorage{
		dir:        dir,
		httpClient: &http.Client{Timeout: timeout},
	}
}

func (s *LocalImageStorage) SaveImages(ctx context.Context, taskID string, images []model.NormalizedImage) ([]model.StoredImage, error) {
	if err := os.MkdirAll(s.dir, 0o755); err != nil {
		return nil, err
	}
	stored := make([]model.StoredImage, 0, len(images))
	for index, image := range images {
		data, mimeType, err := s.imageBytes(ctx, image)
		if err != nil {
			return nil, err
		}
		ext := extensionForMime(mimeType)
		path := filepath.Join(s.dir, util.ImageFileName(taskID, index, ext))
		if err := os.WriteFile(path, data, 0o644); err != nil {
			return nil, err
		}
		stored = append(stored, model.StoredImage{Path: path, MimeType: mimeType})
	}
	return stored, nil
}

func (s *LocalImageStorage) DeleteImages(images []model.StoredImage) error {
	for _, image := range images {
		if image.Path == "" {
			continue
		}
		if err := os.Remove(image.Path); err != nil {
			return err
		}
	}
	return nil
}

func (s *LocalImageStorage) imageBytes(ctx context.Context, image model.NormalizedImage) ([]byte, string, error) {
	switch {
	case image.DataURL != "":
		_, mimeType, data, err := util.NormalizeDataURL(image.DataURL)
		return data, mimeType, err
	case image.B64 != "":
		data, err := base64.StdEncoding.DecodeString(strings.TrimSpace(image.B64))
		return data, defaultMime(image.MimeType), err
	case image.URL != "":
		return s.downloadImage(ctx, image.URL)
	default:
		return nil, "", fmt.Errorf("image has no data")
	}
}

func (s *LocalImageStorage) downloadImage(ctx context.Context, imageURL string) ([]byte, string, error) {
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, imageURL, nil)
	if err != nil {
		return nil, "", err
	}
	response, err := s.httpClient.Do(request)
	if err != nil {
		return nil, "", err
	}
	defer response.Body.Close()
	if response.StatusCode >= 400 {
		return nil, "", NewAppErrorDetail(502, "UPSTREAM_ERROR", "image download failed", response.Status)
	}
	data, err := io.ReadAll(response.Body)
	if err != nil {
		return nil, "", err
	}
	return data, mimeFromResponse(imageURL, response.Header.Get("Content-Type")), nil
}

func mimeFromResponse(imageURL string, contentType string) string {
	mediaType, _, err := mime.ParseMediaType(contentType)
	if err == nil && strings.HasPrefix(mediaType, "image/") {
		return mediaType
	}
	parsed, err := url.Parse(imageURL)
	if err != nil {
		return "image/png"
	}
	switch strings.ToLower(filepath.Ext(parsed.Path)) {
	case ".jpg", ".jpeg":
		return "image/jpeg"
	case ".webp":
		return "image/webp"
	default:
		return "image/png"
	}
}

func extensionForMime(mimeType string) string {
	switch defaultMime(mimeType) {
	case "image/jpeg":
		return "jpg"
	case "image/webp":
		return "webp"
	default:
		return "png"
	}
}

func defaultMime(value string) string {
	if value == "" {
		return "image/png"
	}
	return value
}
