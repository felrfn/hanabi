package api

import (
	"net/http"

	"github.com/felrfn/hanabi/pkg/models"
)

func (s *Server) handleArchive(w http.ResponseWriter, r *http.Request) {
	_, admin, ok := s.requireAdmin(w, r)
	if !ok {
		return
	}
	ctx := r.Context()
	profiles, err := s.accounts.ListProfiles(ctx, admin.WorkspaceID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "internal_error", "failed to load archive")
		return
	}
	categories, err := s.accounts.ListCategories(ctx, admin.WorkspaceID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "internal_error", "failed to load archive")
		return
	}
	groups, err := s.accounts.ListGroups(ctx, admin.WorkspaceID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "internal_error", "failed to load archive")
		return
	}
	links, err := s.publishing.ListLinks(ctx, admin.WorkspaceID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "internal_error", "failed to load archive")
		return
	}
	moderationCategories, err := s.moderation.ListCategories(ctx, admin.WorkspaceID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "internal_error", "failed to load archive")
		return
	}
	comments, err := s.publishing.ListArchivedComments(ctx, admin.WorkspaceID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "internal_error", "failed to load archive")
		return
	}
	contents, err := s.content.ListArchivedContents(ctx, admin.WorkspaceID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "internal_error", "failed to load archive")
		return
	}

	archivedProfiles := make([]models.AccountProfile, 0)
	archivedSocials := make([]models.SocialAccount, 0)
	for _, profile := range profiles {
		if profile.Archived {
			archivedProfiles = append(archivedProfiles, profile)
		}
		for _, account := range profile.SocialAccounts {
			if account.Archived {
				account.ProfileName = profile.Name
				archivedSocials = append(archivedSocials, account)
			}
		}
	}
	archivedCategories := make([]models.AccountCategory, 0)
	for _, category := range categories {
		if category.Archived {
			archivedCategories = append(archivedCategories, category)
		}
	}
	archivedGroups := make([]models.AccountGroup, 0)
	for _, group := range groups {
		if group.Archived {
			archivedGroups = append(archivedGroups, group)
		}
	}
	archivedLinks := make([]models.Link, 0)
	for _, link := range links {
		if link.Archived {
			archivedLinks = append(archivedLinks, link)
		}
	}
	archivedModerationCategories := make([]models.ModerationReasonCategory, 0)
	for _, category := range moderationCategories {
		if category.Archived {
			archivedModerationCategories = append(archivedModerationCategories, category)
		}
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"contents":              contents,
		"profiles":              archivedProfiles,
		"social_accounts":       archivedSocials,
		"account_categories":    archivedCategories,
		"account_groups":        archivedGroups,
		"links":                 archivedLinks,
		"moderation_categories": archivedModerationCategories,
		"comments":              comments,
	})
}
