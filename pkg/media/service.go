package media

import (
	"context"
	"errors"
	"fmt"
	"io"
	"mime"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"github.com/google/uuid"

	"github.com/felrfn/hanabi/pkg/models"
	"github.com/felrfn/hanabi/pkg/sqlite"
)

type Error struct {
	Code    string
	Message string
}

func (e *Error) Error() string { return e.Message }

func invalid(code, message string) error { return &Error{Code: code, Message: message} }

type Service struct {
	store *sqlite.Store
}

func NewService(store *sqlite.Store) *Service {
	return &Service{store: store}
}

var extensionByMIME = map[string]string{
	"image/jpeg":                    ".jpg",
	"image/png":                     ".png",
	"image/webp":                    ".webp",
	"image/gif":                     ".gif",
	"image/bmp":                     ".bmp",
	"image/x-icon":                  ".ico",
	"video/mp4":                     ".mp4",
	"video/webm":                    ".webm",
	"video/avi":                     ".avi",
	"audio/aiff":                    ".aiff",
	"audio/mpeg":                    ".mp3",
	"application/ogg":               ".ogg",
	"audio/midi":                    ".mid",
	"audio/wave":                    ".wav",
	"application/pdf":               ".pdf",
	"application/postscript":        ".ps",
	"application/vnd.ms-fontobject": ".eot",
	"font/ttf":                      ".ttf",
	"font/otf":                      ".otf",
	"font/collection":               ".ttc",
	"font/woff":                     ".woff",
	"font/woff2":                    ".woff2",
	"text/plain":                    ".txt",
	"text/xml":                      ".xml",
	"text/html":                     ".html",
}

func safeExtension(ext string) bool {
	if len(ext) < 2 || len(ext) > 10 || ext[0] != '.' {
		return false
	}
	for _, char := range ext[1:] {
		if (char < 'a' || char > 'z') && (char < 'A' || char > 'Z') && (char < '0' || char > '9') {
			return false
		}
	}
	return true
}

func extensionForMIME(mimeType string) (string, bool) {
	if ext, ok := extensionByMIME[mimeType]; ok {
		return ext, true
	}
	exts, err := mime.ExtensionsByType(mimeType)
	if err != nil {
		return "", false
	}
	for _, ext := range exts {
		if safeExtension(ext) {
			return strings.ToLower(ext), true
		}
	}
	return "", false
}

func (s *Service) Upload(ctx context.Context, workspaceID, actor, mediaRoot, originalName string, reader io.Reader, maxBytes int64, allowedMIMEs string) (models.MediaAsset, error) {
	allowed := map[string]bool{}
	for _, mimeType := range strings.Split(allowedMIMEs, ",") {
		mimeType = strings.ToLower(strings.TrimSpace(mimeType))
		if mimeType != "" {
			allowed[mimeType] = true
		}
	}
	if err := os.MkdirAll(mediaRoot, 0o700); err != nil {
		return models.MediaAsset{}, fmt.Errorf("create media root: %w", err)
	}
	tmp, err := os.CreateTemp(mediaRoot, ".upload-*")
	if err != nil {
		return models.MediaAsset{}, fmt.Errorf("create upload temp: %w", err)
	}
	tmpPath := tmp.Name()
	defer os.Remove(tmpPath)
	source := reader
	if maxBytes > 0 {
		source = io.LimitReader(reader, maxBytes+1)
	}
	head := make([]byte, 512)
	n, readErr := io.ReadFull(source, head)
	if readErr != nil && !errors.Is(readErr, io.ErrUnexpectedEOF) && !errors.Is(readErr, io.EOF) {
		_ = tmp.Close()
		return models.MediaAsset{}, fmt.Errorf("read upload: %w", readErr)
	}
	head = head[:n]
	size := int64(n)
	if _, err := tmp.Write(head); err != nil {
		_ = tmp.Close()
		return models.MediaAsset{}, err
	}
	written, err := io.Copy(tmp, source)
	if err != nil {
		_ = tmp.Close()
		return models.MediaAsset{}, err
	}
	size += written
	if maxBytes > 0 && size > maxBytes {
		_ = tmp.Close()
		return models.MediaAsset{}, invalid("file_too_large", "file exceeds upload size limit")
	}
	if size == 0 {
		_ = tmp.Close()
		return models.MediaAsset{}, invalid("empty_file", "file is empty")
	}
	if err := tmp.Close(); err != nil {
		return models.MediaAsset{}, err
	}
	mimeType := http.DetectContentType(head)
	if idx := strings.Index(mimeType, ";"); idx >= 0 {
		mimeType = strings.TrimSpace(mimeType[:idx])
	}
	if len(allowed) == 0 {
		return models.MediaAsset{}, invalid("invalid_mime", "no allowed file types are configured")
	}
	if !allowed[mimeType] {
		return models.MediaAsset{}, invalid("invalid_mime", "file type is not allowed")
	}
	ext, ok := extensionForMIME(mimeType)
	if !ok {
		return models.MediaAsset{}, invalid("invalid_mime", "file type is not supported")
	}
	now := time.Now()
	local := now.UTC()
	relative := filepath.ToSlash(filepath.Join(workspaceID, local.Format("2006"), local.Format("01"), uuid.NewString()+ext))
	finalPath := filepath.Join(mediaRoot, filepath.FromSlash(relative))
	if err := os.MkdirAll(filepath.Dir(finalPath), 0o700); err != nil {
		return models.MediaAsset{}, fmt.Errorf("create media directory: %w", err)
	}
	if err := os.Chmod(tmpPath, 0o600); err != nil {
		return models.MediaAsset{}, err
	}
	if err := os.Rename(tmpPath, finalPath); err != nil {
		return models.MediaAsset{}, fmt.Errorf("move upload: %w", err)
	}
	thumbnailRelative := ""
	if strings.HasPrefix(mimeType, "video/") {
		candidate := strings.TrimSuffix(relative, filepath.Ext(relative)) + ".thumb.jpg"
		candidateFull := filepath.Join(mediaRoot, filepath.FromSlash(candidate))
		if generateVideoThumbnail(ctx, finalPath, candidateFull) {
			thumbnailRelative = candidate
		}
	}
	id := uuid.NewString()
	asset := sqlite.MediaRecord{
		ID:            id,
		WorkspaceID:   workspaceID,
		RelativePath:  relative,
		ThumbnailPath: thumbnailRelative,
		OriginalName:  filepath.Base(originalName),
		MimeType:      mimeType,
		SizeBytes:     size,
		CreatedAt:     now,
		CreatedBy:     actor,
	}
	if err := s.store.CreateMediaAsset(ctx, asset); err != nil {
		_ = os.Remove(finalPath)
		if thumbnailRelative != "" {
			_ = os.Remove(filepath.Join(mediaRoot, filepath.FromSlash(thumbnailRelative)))
		}
		return models.MediaAsset{}, err
	}
	thumbnailURL := ""
	if thumbnailRelative != "" {
		thumbnailURL = "/api/v1/media/" + id + "/thumbnail"
	}
	return models.MediaAsset{
		ID:           id,
		OriginalName: asset.OriginalName,
		MimeType:     mimeType,
		SizeBytes:    size,
		URL:          "/api/v1/media/" + id,
		ThumbnailURL: thumbnailURL,
	}, nil
}

func generateVideoThumbnail(ctx context.Context, inputPath, outputPath string) bool {
	thumbCtx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	cmd := exec.CommandContext(thumbCtx, "ffmpeg", "-y", "-loglevel", "error",
		"-ss", "0", "-i", inputPath, "-frames:v", "1",
		"-vf", "scale='min(720,iw)':-2", outputPath)
	if err := cmd.Run(); err != nil {
		_ = os.Remove(outputPath)
		return false
	}
	info, err := os.Stat(outputPath)
	return err == nil && info.Size() > 0
}

func (s *Service) OpenThumbnail(ctx context.Context, workspaceID, mediaID, mediaRoot string) (string, string, error) {
	rec, err := s.store.GetMediaRecord(ctx, workspaceID, mediaID)
	if err != nil {
		if errors.Is(err, sqlite.ErrNotFound) {
			return "", "", invalid("not_found", "media not found")
		}
		return "", "", err
	}
	if rec.ThumbnailPath == "" {
		return "", "", invalid("not_found", "thumbnail not found")
	}
	full := filepath.Join(mediaRoot, filepath.FromSlash(rec.ThumbnailPath))
	if _, err := os.Stat(full); err != nil {
		return "", "", invalid("not_found", "thumbnail file not found")
	}
	return full, "image/jpeg", nil
}

func (s *Service) Open(ctx context.Context, workspaceID, mediaID, mediaRoot string) (string, string, error) {
	rec, err := s.store.GetMediaRecord(ctx, workspaceID, mediaID)
	if err != nil {
		if errors.Is(err, sqlite.ErrNotFound) {
			return "", "", invalid("not_found", "media not found")
		}
		return "", "", err
	}
	full := filepath.Join(mediaRoot, filepath.FromSlash(rec.RelativePath))
	if _, err := os.Stat(full); err != nil {
		return "", "", invalid("not_found", "media file not found")
	}
	return full, rec.MimeType, nil
}
