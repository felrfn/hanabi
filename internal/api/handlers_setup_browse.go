package api

import (
	"errors"
	"net/http"
	"os"
	"path/filepath"
	"strings"
)

type browseDirectory struct {
	Name    string `json:"name"`
	Path    string `json:"path"`
	Symlink bool   `json:"symlink"`
}

type browseResponse struct {
	Path        string            `json:"path"`
	Parent      string            `json:"parent"`
	Directories []browseDirectory `json:"directories"`
}

func (s *Server) handleSetupBrowse(w http.ResponseWriter, r *http.Request) {
	configured, err := s.store.IsSetup(r.Context())
	if err != nil {
		writeError(w, http.StatusInternalServerError, "internal_error", "failed to inspect setup state")
		return
	}
	if configured {
		writeError(w, http.StatusConflict, "setup_completed", "setup already completed")
		return
	}
	s.serveBrowse(w, r)
}

func (s *Server) handleSettingsBrowse(w http.ResponseWriter, r *http.Request) {
	if _, _, ok := s.requireAdmin(w, r); !ok {
		return
	}
	s.serveBrowse(w, r)
}

func (s *Server) serveBrowse(w http.ResponseWriter, r *http.Request) {
	path, err := resolveBrowsePath(r.URL.Query().Get("path"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "browse_invalid_path", err.Error())
		return
	}
	info, err := os.Stat(path)
	switch {
	case errors.Is(err, os.ErrNotExist):
		writeError(w, http.StatusNotFound, "browse_not_found", "directory does not exist")
		return
	case err != nil:
		writeError(w, http.StatusBadRequest, "browse_unavailable", "directory cannot be opened")
		return
	case !info.IsDir():
		writeError(w, http.StatusBadRequest, "browse_not_directory", "path is not a directory")
		return
	}
	entries, err := os.ReadDir(path)
	if err != nil {
		writeError(w, http.StatusBadRequest, "browse_unavailable", "directory cannot be listed")
		return
	}
	directories := make([]browseDirectory, 0)
	for _, entry := range entries {
		fullPath := filepath.Join(path, entry.Name())
		isDir := entry.IsDir()
		symlink := entry.Type()&os.ModeSymlink != 0
		if symlink {
			if target, statErr := os.Stat(fullPath); statErr == nil && target.IsDir() {
				isDir = true
			} else {
				isDir = false
			}
		}
		if !isDir {
			continue
		}
		directories = append(directories, browseDirectory{
			Name:    entry.Name(),
			Path:    fullPath,
			Symlink: symlink,
		})
	}
	parent := filepath.Dir(path)
	if parent == path {
		parent = ""
	}
	writeJSON(w, http.StatusOK, browseResponse{
		Path:        path,
		Parent:      parent,
		Directories: directories,
	})
}

func resolveBrowsePath(raw string) (string, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" || raw == "~" {
		home, err := os.UserHomeDir()
		if err != nil || home == "" {
			return "", errors.New("cannot resolve home directory")
		}
		return filepath.Clean(home), nil
	}
	if strings.HasPrefix(raw, "~/") || strings.HasPrefix(raw, "~"+string(filepath.Separator)) {
		home, err := os.UserHomeDir()
		if err != nil || home == "" {
			return "", errors.New("cannot resolve home directory")
		}
		return filepath.Clean(filepath.Join(home, raw[2:])), nil
	}
	if !filepath.IsAbs(raw) {
		return "", errors.New("path must be absolute")
	}
	return filepath.Clean(raw), nil
}
