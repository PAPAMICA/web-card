package httpapi

import (
	"fmt"
	"net/http"
	"time"
)

func (s *Server) handleMe(w http.ResponseWriter, r *http.Request) {
	u := userFromCtx(r.Context())
	orgs, err := s.store.ListUserOrganizations(r.Context(), u.ID)
	if err != nil {
		s.internalError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]interface{}{"user": u, "organizations": orgs})
}

func (s *Server) handleUpdateMe(w http.ResponseWriter, r *http.Request) {
	u := userFromCtx(r.Context())
	var body struct {
		DisplayName      string `json:"display_name"`
		Locale           string `json:"locale"`
		NotifyLeadEmails *bool  `json:"notify_lead_emails"`
	}
	if err := readJSON(r, &body); err != nil {
		badRequest(w, "requête invalide")
		return
	}
	if body.Locale != "en" {
		body.Locale = "fr"
	}
	notify := u.NotifyLeadEmails
	if body.NotifyLeadEmails != nil {
		notify = *body.NotifyLeadEmails
	}
	if err := s.store.UpdateUserProfile(r.Context(), u.ID, trimLen(body.DisplayName, 120), body.Locale, notify); err != nil {
		s.internalError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func (s *Server) handleListSessions(w http.ResponseWriter, r *http.Request) {
	u := userFromCtx(r.Context())
	list, err := s.store.ListUserSessions(r.Context(), u.ID, sessionHashFromCtx(r.Context()))
	if err != nil {
		s.internalError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, list)
}

func (s *Server) handleRevokeSession(w http.ResponseWriter, r *http.Request) {
	u := userFromCtx(r.Context())
	id, ok := uuidParam(r, "sessionID")
	if !ok {
		notFound(w)
		return
	}
	if err := s.store.DeleteSessionByID(r.Context(), u.ID, id); err != nil {
		s.storeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func (s *Server) handleLogoutOthers(w http.ResponseWriter, r *http.Request) {
	u := userFromCtx(r.Context())
	n, err := s.store.DeleteUserSessions(r.Context(), u.ID, sessionHashFromCtx(r.Context()))
	if err != nil {
		s.internalError(w, r, err)
		return
	}
	s.audit(r, "account.logout_others", "user", u.ID.String(), nil, map[string]interface{}{"sessions": n})
	writeJSON(w, http.StatusOK, map[string]int64{"revoked": n})
}

// handleExportAccount returns the user's personal data (GDPR right of access).
func (s *Server) handleExportAccount(w http.ResponseWriter, r *http.Request) {
	u := userFromCtx(r.Context())
	data, err := s.store.UserExport(r.Context(), u.ID)
	if err != nil {
		s.storeError(w, r, err)
		return
	}
	sessions, _ := s.store.ListUserSessions(r.Context(), u.ID, "")
	data["sessions"] = sessions
	w.Header().Set("Content-Disposition", fmt.Sprintf(`attachment; filename="webcard-export-%s.json"`, time.Now().Format("2006-01-02")))
	s.audit(r, "account.exported", "user", u.ID.String(), nil, nil)
	writeJSON(w, http.StatusOK, data)
}
