package api

import (
	"log"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/go-chi/chi/v5"

	"github.com/felrfn/hanabi/internal/config"
	"github.com/felrfn/hanabi/pkg/accounts"
	"github.com/felrfn/hanabi/pkg/auth"
	"github.com/felrfn/hanabi/pkg/content"
	"github.com/felrfn/hanabi/pkg/credentials"
	"github.com/felrfn/hanabi/pkg/media"
	"github.com/felrfn/hanabi/pkg/moderation"
	"github.com/felrfn/hanabi/pkg/publishing"
	"github.com/felrfn/hanabi/pkg/setup"
	"github.com/felrfn/hanabi/pkg/sqlite"
	"github.com/felrfn/hanabi/pkg/tasks"
	"github.com/felrfn/hanabi/pkg/update"
)

type Server struct {
	cfg             config.Config
	store           *sqlite.Store
	setup           *setup.Service
	auth            *auth.Service
	accounts        *accounts.Service
	content         *content.Service
	media           *media.Service
	moderation      *moderation.Service
	publishing      *publishing.Service
	tasks           *tasks.Service
	update          *update.Service
	vault           *credentials.Vault
	sessions        *auth.SessionManager
	web             http.Handler
	version         string
	unlockMu        sync.Mutex
	mediaMu         sync.RWMutex
	unlockFailures  map[string][]time.Time
	publicMu        sync.Mutex
	publicHits      map[string][]time.Time
	publicLastSweep time.Time
	updateMu        sync.Mutex
	updateChecks    map[string][]time.Time
	updateLastSweep time.Time
}

func NewServer(cfg config.Config, store *sqlite.Store, setupSvc *setup.Service, authSvc *auth.Service, accountsSvc *accounts.Service, contentSvc *content.Service, mediaSvc *media.Service, moderationSvc *moderation.Service, publishingSvc *publishing.Service, tasksSvc *tasks.Service, updateSvc *update.Service, vault *credentials.Vault, sessions *auth.SessionManager, web http.Handler, version string) *Server {
	return &Server{cfg: cfg, store: store, setup: setupSvc, auth: authSvc, accounts: accountsSvc, content: contentSvc, media: mediaSvc, moderation: moderationSvc, publishing: publishingSvc, tasks: tasksSvc, update: updateSvc, vault: vault, sessions: sessions, web: web, version: version, unlockFailures: make(map[string][]time.Time), publicHits: make(map[string][]time.Time), updateChecks: make(map[string][]time.Time)}
}

func (s *Server) Router() http.Handler {
	r := chi.NewRouter()
	r.Use(s.recoverer)
	r.Use(s.securityHeaders)
	r.Use(s.accessLog)

	r.Get("/healthz", s.handleHealth)
	r.Get("/api/public/v1/refs/{code}", s.handlePublicReference)
	r.Route("/api/v1", func(r chi.Router) {
		r.Use(s.apiHeaders)
		r.Get("/health", s.handleHealth)

		r.Get("/setup/status", s.handleSetupStatus)
		r.Get("/setup/browse", s.handleSetupBrowse)
		r.Post("/setup", s.handleSetup)

		r.Get("/auth/session", s.handleSession)
		r.Post("/auth/login", s.handleLogin)
		r.Post("/auth/logout", s.handleLogout)

		r.Get("/settings", s.handleGetSettings)
		r.Patch("/settings", s.handlePatchSettings)
		r.Get("/settings/browse", s.handleSettingsBrowse)
		r.Post("/settings/password", s.handleChangePassword)
		r.Get("/update", s.handleUpdateStatus)
		r.Post("/update/check", s.handleUpdateCheck)
		r.Post("/update/dismiss", s.handleUpdateDismiss)

		r.Get("/database/backup", s.handleBackupDownload)
		r.Post("/database/reset", s.handleResetData)
		r.Get("/archive", s.handleArchive)

		r.Post("/media", s.handleUploadMedia)
		r.Get("/media/{mediaID}", s.handleServeMedia)
		r.Get("/media/{mediaID}/thumbnail", s.handleServeMediaThumbnail)

		r.Get("/contents", s.handleListContents)
		r.Post("/contents", s.handleCreateContent)
		r.Post("/contents/move-to-cart", s.handleMoveContentsToCart)
		r.Get("/contents/{contentID}", s.handleGetContent)
		r.Patch("/contents/{contentID}", s.handleUpdateContent)
		r.Delete("/contents/{contentID}", s.handleDeleteContent)
		r.Post("/contents/{contentID}/comments", s.handleCreateContentComment)
		r.Patch("/contents/{contentID}/comments/{commentID}", s.handleUpdateContentComment)
		r.Delete("/contents/{contentID}/comments/{commentID}", s.handleDeleteContentComment)
		r.Post("/contents/{contentID}/variants", s.handleCreateVariant)
		r.Patch("/variants/{variantID}", s.handleUpdateVariant)
		r.Post("/contents/{contentID}/targets", s.handleAddTargets)
		r.Patch("/distributions/{distributionID}", s.handleUpdateDistribution)
		r.Get("/social-accounts/{accountID}/queue", s.handleGetQueue)
		r.Put("/social-accounts/{accountID}/queue", s.handleReorderQueue)
		r.Get("/dashboard", s.handleDashboard)
		r.Get("/tasks", s.handleListTasks)
		r.Put("/tasks/order", s.handleReorderTasks)
		r.Patch("/tasks/{taskID}", s.handleUpdateTask)
		r.Post("/contents/{contentID}/posting-session", s.handlePostingSession)
		r.Post("/contents/{contentID}/bulk-publish", s.handleBulkPublish)
		r.Get("/calendar", s.handleCalendar)
		r.Get("/distributions", s.handleSearchDistributions)

		r.Get("/links", s.handleListLinks)
		r.Post("/links", s.handleCreateLink)
		r.Get("/links/{linkID}", s.handleGetLink)
		r.Patch("/links/{linkID}", s.handleUpdateLink)
		r.Delete("/links/{linkID}", s.handleDeleteLink)
		r.Post("/links/{linkID}/replacement-preview", s.handlePreviewLinkReplacement)
		r.Post("/links/{linkID}/replace", s.handleReplaceLink)
		r.Get("/distributions/{distributionID}", s.handleGetDistribution)
		r.Get("/distributions/{distributionID}/comments", s.handleListComments)
		r.Post("/distributions/{distributionID}/comments", s.handleCreateComment)
		r.Patch("/comments/{commentID}", s.handleUpdateComment)
		r.Delete("/comments/{commentID}", s.handleDeleteComment)
		r.Put("/distributions/{distributionID}/comments/order", s.handleReorderComments)
		r.Patch("/link-usages/{usageID}", s.handleUpdateLinkUsage)
		r.Post("/distributions/{distributionID}/publish", s.handlePublishDistribution)
		r.Patch("/publication-records/{recordID}", s.handleUpdatePublicationRecord)
		r.Get("/history/publications", s.handlePublicationHistory)
		r.Get("/history/activity", s.handleActivityHistory)

		r.Get("/moderation/categories", s.handleListModerationCategories)
		r.Post("/moderation/categories", s.handleCreateModerationCategory)
		r.Patch("/moderation/categories/{categoryID}", s.handleUpdateModerationCategory)
		r.Delete("/moderation/categories/{categoryID}", s.handleDeleteModerationCategory)
		r.Get("/moderation/cases", s.handleListModerationCases)
		r.Post("/moderation/cases", s.handleCreateModerationCase)
		r.Get("/moderation/cases/{caseID}", s.handleGetModerationCase)
		r.Patch("/moderation/cases/{caseID}", s.handleUpdateModerationCase)
		r.Post("/moderation/cases/{caseID}/distributions", s.handleLinkModerationDistribution)
		r.Get("/moderation/replacements/preview", s.handleReplacementPreview)
		r.Post("/moderation/cases/{caseID}/replacements", s.handleCreateReplacement)
		r.Get("/moderation/cases/{caseID}/comment-replacement-preview", s.handleCommentReplacementPreview)

		r.Get("/platforms", s.handlePlatforms)
		r.Get("/categories", s.handleListCategories)
		r.Post("/categories", s.handleCreateCategory)
		r.Patch("/categories/{categoryID}", s.handleUpdateCategory)
		r.Delete("/categories/{categoryID}", s.handleDeleteCategory)
		r.Get("/accounts", s.handleListProfiles)
		r.Post("/accounts", s.handleCreateProfile)
		r.Get("/accounts/{profileID}", s.handleGetProfile)
		r.Patch("/accounts/{profileID}", s.handleUpdateProfile)
		r.Delete("/accounts/{profileID}", s.handleDeleteProfile)
		r.Post("/accounts/{profileID}/credentials/reveal", s.handleRevealProfileCredentials)
		r.Patch("/social-accounts/{accountID}", s.handleUpdateSocialAccount)
		r.Delete("/social-accounts/{accountID}", s.handleDeleteSocialAccount)
		r.Put("/social-accounts/{accountID}/credentials", s.handleSetCredentialOverride)
		r.Delete("/social-accounts/{accountID}/credentials", s.handleClearCredentialOverride)
		r.Post("/social-accounts/{accountID}/credentials/reveal", s.handleRevealSocialAccountCredentials)
		r.Get("/groups", s.handleListGroups)
		r.Post("/groups", s.handleCreateGroup)
		r.Patch("/groups/{groupID}", s.handleUpdateGroup)
		r.Delete("/groups/{groupID}", s.handleDeleteGroup)
		r.Get("/credentials/status", s.handleCredentialStatus)
		r.Post("/credentials/unlock", s.handleCredentialUnlock)
		r.Post("/credentials/lock", s.handleCredentialLock)
	})
	r.NotFound(func(w http.ResponseWriter, r *http.Request) {
		if strings.HasPrefix(r.URL.Path, "/api/") {
			writeError(w, http.StatusNotFound, "not_found", "endpoint not found")
			return
		}
		if r.Method != http.MethodGet && r.Method != http.MethodHead {
			writeError(w, http.StatusMethodNotAllowed, "method_not_allowed", "method not allowed")
			return
		}
		s.web.ServeHTTP(w, r)
	})
	return r
}

func (s *Server) handleHealth(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{"status": "ok", "version": s.version})
}

func (s *Server) recoverer(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			if rec := recover(); rec != nil {
				log.Printf("panic: %v", rec)
				writeError(w, http.StatusInternalServerError, "internal_error", "internal server error")
			}
		}()
		next.ServeHTTP(w, r)
	})
}

func (s *Server) securityHeaders(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("Referrer-Policy", "same-origin")
		w.Header().Set("X-Frame-Options", "DENY")
		w.Header().Set("Content-Security-Policy", "default-src 'self'; img-src 'self' data: blob:; style-src 'self' 'unsafe-inline'; script-src 'self'; connect-src 'self'; frame-ancestors 'none'; base-uri 'self'; form-action 'self'")
		next.ServeHTTP(w, r)
	})
}

func (s *Server) accessLog(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		next.ServeHTTP(w, r)
		if strings.HasPrefix(r.URL.Path, "/api/") {
			log.Printf("%s %s %s", r.Method, r.URL.Path, time.Since(start).Round(time.Millisecond))
		}
	})
}

func (s *Server) apiHeaders(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		next.ServeHTTP(w, r)
	})
}
