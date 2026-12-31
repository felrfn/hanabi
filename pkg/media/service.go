package media

import (
	"bytes"
	"context"
	"crypto/sha256"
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

func normalizeKind(kind string) (string, bool) {
	switch strings.TrimSpace(kind) {
	case "", "content":
		return "content", true
	case "comment":
		return "comment", true
	case "avatar":
		return "avatar", true
	default:
		return "", false
	}
}

func mediaRelativePath(kind, workspaceID, id, ext string, now time.Time) string {
	local := now.UTC()
	switch kind {
	case "avatar":
		return filepath.ToSlash(filepath.Join(".avatars", workspaceID, id+ext))
	case "comment":
		return filepath.ToSlash(filepath.Join("comment", workspaceID, local.Format("2006"), local.Format("01"), id+ext))
	default:
		return filepath.ToSlash(filepath.Join("content", workspaceID, local.Format("2006"), local.Format("01"), id+ext))
	}
}

func mediaThumbnailPath(kind, workspaceID, id string) string {
	switch kind {
	case "comment":
		return filepath.ToSlash(filepath.Join("comment", ".thumbnails", workspaceID, id+".jpg"))
	case "content":
		return filepath.ToSlash(filepath.Join("content", ".thumbnails", workspaceID, id+".jpg"))
	default:
		return ""
	}
}

func (s *Service) Upload(ctx context.Context, workspaceID, actor, mediaRoot, kind, originalName string, reader io.Reader, maxBytes int64, allowedMIMEs string) (models.MediaAsset, error) {
	kind, ok := normalizeKind(kind)
	if !ok {
		return models.MediaAsset{}, invalid("invalid_media_kind", "media kind must be content, comment, or avatar")
	}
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
	if kind == "avatar" && !strings.HasPrefix(mimeType, "image/") {
		return models.MediaAsset{}, invalid("invalid_mime", "avatar must be an image")
	}
	ext, ok := extensionForMIME(mimeType)
	if !ok {
		return models.MediaAsset{}, invalid("invalid_mime", "file type is not supported")
	}
	now := time.Now()
	id := uuid.NewString()
	relative := mediaRelativePath(kind, workspaceID, id, ext, now)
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
	if candidate := mediaThumbnailPath(kind, workspaceID, id); candidate != "" && strings.HasPrefix(mimeType, "video/") {
		candidateFull := filepath.Join(mediaRoot, filepath.FromSlash(candidate))
		if err := os.MkdirAll(filepath.Dir(candidateFull), 0o700); err != nil {
			return models.MediaAsset{}, fmt.Errorf("create thumbnail directory: %w", err)
		}
		if generateVideoThumbnail(ctx, finalPath, candidateFull) {
			thumbnailRelative = candidate
		}
	}
	asset := sqlite.MediaRecord{
		ID:            id,
		WorkspaceID:   workspaceID,
		Kind:          kind,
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
		Kind:         kind,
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

func (s *Service) MoveRoot(ctx context.Context, oldRoot, newRoot string) error {
	newRoot = strings.TrimSpace(newRoot)
	if newRoot == "" || !filepath.IsAbs(newRoot) {
		return invalid("invalid_media_root", "media root must be an absolute path")
	}
	oldAbs, err := filepath.Abs(oldRoot)
	if err != nil {
		return invalid("invalid_media_root", "old media root is invalid")
	}
	newAbs, err := filepath.Abs(newRoot)
	if err != nil {
		return invalid("invalid_media_root", "media root must be an absolute path")
	}
	if filepath.Clean(oldAbs) == filepath.Clean(newAbs) {
		return invalid("invalid_media_root", "new media root must differ from the current media root")
	}
	if filepath.Dir(newAbs) == newAbs {
		return invalid("invalid_media_root", "media root cannot be the filesystem root")
	}
	if pathsOverlap(oldAbs, newAbs) {
		return invalid("invalid_media_root", "new media root must not overlap the current media root")
	}
	info, err := os.Stat(oldAbs)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			if err := os.MkdirAll(newAbs, 0o700); err != nil {
				return invalid("invalid_media_root", "media root is not writable")
			}
			return nil
		}
		return err
	}
	if !info.IsDir() {
		return invalid("invalid_media_root", "old media root is not a directory")
	}
	if err := os.MkdirAll(newAbs, 0o700); err != nil {
		return invalid("invalid_media_root", "media root is not writable")
	}
	copied := make([]string, 0)
	err = filepath.WalkDir(oldAbs, func(path string, entry os.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if ctx.Err() != nil {
			return ctx.Err()
		}
		if entry.IsDir() {
			rel, err := filepath.Rel(oldAbs, path)
			if err != nil {
				return err
			}
			if rel == "." {
				return nil
			}
			return os.MkdirAll(filepath.Join(newAbs, rel), 0o700)
		}
		rel, err := filepath.Rel(oldAbs, path)
		if err != nil {
			return err
		}
		target := filepath.Join(newAbs, rel)
		if existing, err := os.Stat(target); err == nil {
			if existing.IsDir() {
				return invalid("media_root_conflict", "destination contains a conflicting directory")
			}
			same, err := sameFileContent(path, target)
			if err != nil {
				return err
			}
			if !same {
				return invalid("media_root_conflict", "destination contains a conflicting file")
			}
			return nil
		} else if !errors.Is(err, os.ErrNotExist) {
			return err
		}
		if err := os.MkdirAll(filepath.Dir(target), 0o700); err != nil {
			return err
		}
		if err := copyFile(path, target); err != nil {
			return err
		}
		if same, err := sameFileContent(path, target); err != nil || !same {
			if err != nil {
				return err
			}
			return invalid("media_root_conflict", "copied file verification failed")
		}
		copied = append(copied, target)
		return nil
	})
	if err != nil {
		for _, path := range copied {
			_ = os.Remove(path)
		}
		var mediaErr *Error
		if errors.As(err, &mediaErr) {
			return err
		}
		if errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded) {
			return invalid("media_root_move_failed", "media move was cancelled")
		}
		return invalid("media_root_move_failed", "failed to copy media files")
	}
	return nil
}

func copyFile(source, target string) error {
	src, err := os.Open(source)
	if err != nil {
		return err
	}
	defer src.Close()
	info, err := src.Stat()
	if err != nil {
		return err
	}
	dst, err := os.OpenFile(target, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, info.Mode().Perm())
	if err != nil {
		return err
	}
	if _, err := io.Copy(dst, src); err != nil {
		_ = dst.Close()
		return err
	}
	if err := dst.Sync(); err != nil {
		_ = dst.Close()
		return err
	}
	return dst.Close()
}

func sameFileContent(a, b string) (bool, error) {
	ha, err := fileHash(a)
	if err != nil {
		return false, err
	}
	hb, err := fileHash(b)
	if err != nil {
		return false, err
	}
	return bytes.Equal(ha, hb), nil
}

func pathsOverlap(a, b string) bool {
	return pathWithin(a, b) || pathWithin(b, a)
}

func pathWithin(path, root string) bool {
	rel, err := filepath.Rel(root, path)
	if err != nil {
		return false
	}
	return rel == "." || (rel != ".." && !strings.HasPrefix(rel, ".."+string(filepath.Separator)))
}

func fileHash(path string) ([]byte, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer file.Close()
	hash := sha256.New()
	if _, err := io.Copy(hash, file); err != nil {
		return nil, err
	}
	return hash.Sum(nil), nil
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
