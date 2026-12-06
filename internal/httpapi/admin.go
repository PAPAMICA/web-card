package httpapi

import (
	"errors"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/google/uuid"

	"github.com/PAPAMICA/web-card/internal/auth"
	"github.com/PAPAMICA/web-card/internal/carddata"
	"github.com/PAPAMICA/web-card/internal/models"
	"github.com/PAPAMICA/web-card/internal/store"
)

func (s *Server) handleAdminStats(w http.ResponseWriter, r *http.Request) {
	g, err := s.store.GlobalStats(r.Context())
	if err != nil {
		s.internalError(w, r, err)
		return
	}
	sum, err := s.store.Analytics(r.Context(), store.AnalyticsScope{}, 30)
	if err != nil {
		s.internalError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]interface{}{"stats": g, "analytics": sum})
}

// --- users ---

func (s *Server) handleAdminUsers(w http.ResponseWriter, r *http.Request) {
	list, err := s.store.ListUsers(r.Context(), r.URL.Query().Get("q"))
	if err != nil {
		s.internalError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, list)
}

func (s *Server) handleAdminUser(w http.ResponseWriter, r *http.Request) {
	id, ok := uuidParam(r, "userID")
	if !ok {
		notFound(w)
		return
	}
	u, err := s.store.GetUserByID(r.Context(), id)
	if err != nil {
		s.storeError(w, r, err)
		return
	}
	orgs, err := s.store.ListUserOrganizations(r.Context(), id)
	if err != nil {
		s.internalError(w, r, err)
		return
	}
	cards, err := s.store.ListCardsForUser(r.Context(), id)
	if err != nil {
		s.internalError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]interface{}{"user": u, "organizations": orgs, "cards": cards})
}

func (s *Server) handleAdminUpdateUser(w http.ResponseWriter, r *http.Request) {
	id, ok := uuidParam(r, "userID")
	if !ok {
		notFound(w)
		return
	}
	var body struct {
		DisplayName  string `json:"display_name"`
		IsSuperAdmin bool   `json:"is_super_admin"`
		Disabled     bool   `json:"disabled"`
	}
	if err := readJSON(r, &body); err != nil {
		badRequest(w, "requête invalide")
		return
	}
	me := userFromCtx(r.Context())
	if id == me.ID && (!body.IsSuperAdmin || body.Disabled) {
		jsonError(w, http.StatusConflict, "self_lockout", "vous ne pouvez pas retirer vos propres droits")
		return
	}
	if err := s.store.AdminUpdateUser(r.Context(), id, trimLen(body.DisplayName, 120), body.IsSuperAdmin, body.Disabled); err != nil {
		s.storeError(w, r, err)
		return
	}
	s.audit(r, "admin.user_updated", "user", id.String(), nil, map[string]interface{}{"super_admin": body.IsSuperAdmin, "disabled": body.Disabled})
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

// --- organisations ---

func (s *Server) handleAdminOrgs(w http.ResponseWriter, r *http.Request) {
	list, err := s.store.ListOrganizations(r.Context(), r.URL.Query().Get("q"))
	if err != nil {
		s.internalError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, list)
}

func (s *Server) handleAdminCreateOrg(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Name       string         `json:"name"`
		OwnerEmail string         `json:"owner_email"`
		Role       models.OrgRole `json:"role"`
		Lang       string         `json:"lang"`
	}
	if err := readJSON(r, &body); err != nil || trimLen(body.Name, 120) == "" {
		badRequest(w, "nom requis")
		return
	}
	org, err := s.store.CreateOrganization(r.Context(), trimLen(body.Name, 120))
	if err != nil {
		s.internalError(w, r, err)
		return
	}
	s.audit(r, "admin.org_created", "organization", org.ID.String(), &org.ID, map[string]interface{}{"name": org.Name})
	if email := strings.ToLower(strings.TrimSpace(body.OwnerEmail)); email != "" {
		if !validEmail(email) {
			badRequest(w, "adresse e-mail invalide")
			return
		}
		if body.Role == "" {
			body.Role = models.RoleOwner
		}
		if _, err := s.inviteAndMail(r, org.ID, email, body.Role, body.Lang); err != nil {
			s.invitationError(w, r, err)
			return
		}
		s.audit(r, "invitation.created", "organization", org.ID.String(), &org.ID, map[string]interface{}{"email": email, "role": body.Role})
	}
	writeJSON(w, http.StatusCreated, org)
}

func (s *Server) handleAdminOrg(w http.ResponseWriter, r *http.Request) {
	id, ok := uuidParam(r, "orgID")
	if !ok {
		notFound(w)
		return
	}
	org, err := s.store.GetOrganization(r.Context(), id)
	if err != nil {
		s.storeError(w, r, err)
		return
	}
	members, err := s.store.ListOrgMembers(r.Context(), id)
	if err != nil {
		s.internalError(w, r, err)
		return
	}
	cards, err := s.store.ListOrgCards(r.Context(), id)
	if err != nil {
		s.internalError(w, r, err)
		return
	}
	inv, err := s.store.ListInvitations(r.Context(), &id)
	if err != nil {
		s.internalError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]interface{}{"organization": org, "members": members, "cards": cards, "invitations": inv, "brand": s.brandOf(r, id)})
}

func (s *Server) handleAdminUpdateOrg(w http.ResponseWriter, r *http.Request) {
	id, ok := uuidParam(r, "orgID")
	if !ok {
		notFound(w)
		return
	}
	var body struct {
		Name     string `json:"name"`
		Disabled bool   `json:"disabled"`
	}
	if err := readJSON(r, &body); err != nil || trimLen(body.Name, 120) == "" {
		badRequest(w, "nom requis")
		return
	}
	if err := s.store.UpdateOrganization(r.Context(), id, trimLen(body.Name, 120), body.Disabled); err != nil {
		s.storeError(w, r, err)
		return
	}
	s.audit(r, "admin.org_updated", "organization", id.String(), &id, map[string]interface{}{"name": body.Name, "disabled": body.Disabled})
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

// handleAdminAddMember adds an existing user directly (no e-mail round trip).
func (s *Server) handleAdminAddMember(w http.ResponseWriter, r *http.Request) {
	orgID, ok := uuidParam(r, "orgID")
	if !ok {
		notFound(w)
		return
	}
	var body struct {
		Email string         `json:"email"`
		Role  models.OrgRole `json:"role"`
	}
	if err := readJSON(r, &body); err != nil || !models.ValidOrgRole(body.Role) {
		badRequest(w, "rôle invalide")
		return
	}
	u, err := s.store.GetUserByEmail(r.Context(), strings.ToLower(strings.TrimSpace(body.Email)))
	if err != nil {
		jsonError(w, http.StatusNotFound, "user_not_found", "utilisateur inconnu : envoyez plutôt une invitation")
		return
	}
	if err := s.store.AddOrgMember(r.Context(), orgID, u.ID, body.Role); err != nil {
		s.storeError(w, r, err)
		return
	}
	s.audit(r, "admin.member_added", "user", u.ID.String(), &orgID, map[string]interface{}{"role": body.Role})
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

// --- cards ---

func (s *Server) handleAdminCards(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	f := store.CardFilter{Query: q.Get("q"), Source: q.Get("source"), Status: q.Get("status")}
	if id, err := uuid.Parse(q.Get("org")); err == nil {
		f.OrgID = &id
	}
	list, err := s.store.AdminListCards(r.Context(), f)
	if err != nil {
		s.internalError(w, r, err)
		return
	}
	acc := orgAccess{SuperAdmin: true}
	out := make([]cardView, 0, len(list))
	for i := range list {
		out = append(out, s.viewCard(r, &list[i], acc))
	}
	writeJSON(w, http.StatusOK, out)
}

func (s *Server) handleAdminTransferCard(w http.ResponseWriter, r *http.Request) {
	c, _, ok := s.loadCard(w, r)
	if !ok {
		return
	}
	var body struct {
		OrganizationID uuid.UUID  `json:"organization_id"`
		OwnerUserID    *uuid.UUID `json:"owner_user_id"`
	}
	if err := readJSON(r, &body); err != nil {
		badRequest(w, "requête invalide")
		return
	}
	if _, err := s.store.GetOrganization(r.Context(), body.OrganizationID); err != nil {
		badRequest(w, "organisation inconnue")
		return
	}
	if body.OwnerUserID != nil {
		if _, member, err := s.store.UserOrgRole(r.Context(), body.OrganizationID, *body.OwnerUserID); err != nil || !member {
			badRequest(w, "le titulaire doit être membre de l'organisation cible")
			return
		}
	}
	if err := s.store.TransferCard(r.Context(), c.ID, body.OrganizationID, body.OwnerUserID); err != nil {
		s.storeError(w, r, err)
		return
	}
	s.audit(r, "admin.card_transferred", "card", c.ID.String(), &body.OrganizationID, map[string]interface{}{
		"public_id": c.PublicID, "from_org": c.OrganizationID.String(), "owner": body.OwnerUserID,
	})
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func (s *Server) handleAdminRestoreCard(w http.ResponseWriter, r *http.Request) {
	c, _, ok := s.loadCard(w, r)
	if !ok {
		return
	}
	if err := s.store.RestoreCard(r.Context(), c.ID); err != nil {
		s.storeError(w, r, err)
		return
	}
	s.audit(r, "admin.card_restored", "card", c.ID.String(), &c.OrganizationID, map[string]interface{}{"public_id": c.PublicID})
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

// handleAdminRestoreVCard makes an imported card serve its original vCard file again.
func (s *Server) handleAdminRestoreVCard(w http.ResponseWriter, r *http.Request) {
	c, _, ok := s.loadCard(w, r)
	if !ok {
		return
	}
	if !c.HasOriginal || len(s.readOriginal(c)) == 0 {
		badRequest(w, "aucun vCard d'origine pour cette carte")
		return
	}
	if err := s.store.SetVCardPristine(r.Context(), c.ID, true); err != nil {
		s.internalError(w, r, err)
		return
	}
	s.audit(r, "admin.vcard_restored", "card", c.ID.String(), &c.OrganizationID, map[string]interface{}{"public_id": c.PublicID})
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

// --- invitations ---

func (s *Server) handleAdminInvitations(w http.ResponseWriter, r *http.Request) {
	list, err := s.store.ListInvitations(r.Context(), nil)
	if err != nil {
		s.internalError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, list)
}

func (s *Server) handleAdminCreateInvitation(w http.ResponseWriter, r *http.Request) {
	var body struct {
		OrganizationID uuid.UUID      `json:"organization_id"`
		Email          string         `json:"email"`
		Role           models.OrgRole `json:"role"`
		Lang           string         `json:"lang"`
		CardIDs        []uuid.UUID    `json:"card_ids"`
	}
	if err := readJSON(r, &body); err != nil {
		badRequest(w, "requête invalide")
		return
	}
	email := strings.ToLower(strings.TrimSpace(body.Email))
	if !validEmail(email) {
		jsonError(w, http.StatusBadRequest, "invalid_email", "adresse e-mail invalide")
		return
	}
	if _, err := s.store.GetOrganization(r.Context(), body.OrganizationID); err != nil {
		badRequest(w, "organisation inconnue")
		return
	}
	if body.Role == "" {
		body.Role = models.RoleMember
	}
	if !s.cardsExist(w, r, body.CardIDs) {
		return
	}
	id, err := s.inviteAndMail(r, body.OrganizationID, email, body.Role, body.Lang, body.CardIDs...)
	if err != nil {
		s.invitationError(w, r, err)
		return
	}
	s.audit(r, "invitation.created", "invitation", id.String(), &body.OrganizationID, map[string]interface{}{"email": email, "role": body.Role, "cards": len(body.CardIDs)})
	writeJSON(w, http.StatusCreated, map[string]string{"id": id.String()})
}

func (s *Server) cardsExist(w http.ResponseWriter, r *http.Request, ids []uuid.UUID) bool {
	if len(ids) > 200 {
		badRequest(w, "trop de cartes sélectionnées")
		return false
	}
	for _, id := range ids {
		c, err := s.store.GetCard(r.Context(), id)
		if err != nil || c.DeletedAt != nil {
			badRequest(w, "carte inconnue ou supprimée")
			return false
		}
	}
	return true
}

// handleAdminAssignCards gives one or several cards to a user: an existing
// account (by id or e-mail) becomes their owner right away, an unknown e-mail
// receives an invitation and gets the cards when accepting it.
func (s *Server) handleAdminAssignCards(w http.ResponseWriter, r *http.Request) {
	var body struct {
		CardIDs        []uuid.UUID    `json:"card_ids"`
		OrganizationID uuid.UUID      `json:"organization_id"`
		UserID         *uuid.UUID     `json:"user_id"`
		Email          string         `json:"email"`
		Role           models.OrgRole `json:"role"`
		Lang           string         `json:"lang"`
	}
	if err := readJSON(r, &body); err != nil || len(body.CardIDs) == 0 {
		badRequest(w, "sélectionnez au moins une carte")
		return
	}
	if !s.cardsExist(w, r, body.CardIDs) {
		return
	}
	if _, err := s.store.GetOrganization(r.Context(), body.OrganizationID); err != nil {
		badRequest(w, "organisation inconnue")
		return
	}
	if body.Role == "" {
		body.Role = models.RoleMember
	}
	if !models.ValidOrgRole(body.Role) {
		badRequest(w, "rôle invalide")
		return
	}
	var target *models.User
	switch {
	case body.UserID != nil:
		u, err := s.store.GetUserByID(r.Context(), *body.UserID)
		if err != nil {
			badRequest(w, "utilisateur inconnu")
			return
		}
		target = u
	default:
		email := strings.ToLower(strings.TrimSpace(body.Email))
		if !validEmail(email) {
			jsonError(w, http.StatusBadRequest, "invalid_email", "adresse e-mail invalide")
			return
		}
		u, err := s.store.GetUserByEmail(r.Context(), email)
		if err != nil && !store.IsNoRows(err) {
			s.internalError(w, r, err)
			return
		}
		if err != nil {
			id, err := s.inviteAndMail(r, body.OrganizationID, email, body.Role, body.Lang, body.CardIDs...)
			if err != nil {
				s.invitationError(w, r, err)
				return
			}
			s.audit(r, "invitation.created", "invitation", id.String(), &body.OrganizationID, map[string]interface{}{"email": email, "role": body.Role, "cards": len(body.CardIDs)})
			writeJSON(w, http.StatusOK, map[string]interface{}{"status": "invited", "invitation_id": id.String(), "cards": len(body.CardIDs)})
			return
		}
		target = u
	}
	if target.DisabledAt != nil {
		badRequest(w, "ce compte est désactivé")
		return
	}
	// The owner must belong to the organisation; never downgrade an existing role.
	if _, member, err := s.store.UserOrgRole(r.Context(), body.OrganizationID, target.ID); err != nil {
		s.internalError(w, r, err)
		return
	} else if !member {
		if err := s.store.AddOrgMember(r.Context(), body.OrganizationID, target.ID, body.Role); err != nil {
			s.internalError(w, r, err)
			return
		}
		s.audit(r, "member.added", "user", target.ID.String(), &body.OrganizationID, map[string]interface{}{"role": body.Role, "via": "card_assignment"})
	}
	for _, id := range body.CardIDs {
		c, _ := s.store.GetCard(r.Context(), id)
		if err := s.store.TransferCard(r.Context(), id, body.OrganizationID, &target.ID); err != nil {
			s.storeError(w, r, err)
			return
		}
		s.audit(r, "card.assigned", "card", id.String(), &body.OrganizationID, map[string]interface{}{
			"public_id": c.PublicID, "owner": target.ID.String(), "email": target.Email, "from_org": c.OrganizationID.String(),
		})
	}
	writeJSON(w, http.StatusOK, map[string]interface{}{"status": "assigned", "user_id": target.ID.String(), "cards": len(body.CardIDs)})
}

func (s *Server) adminInvitation(w http.ResponseWriter, r *http.Request) (*store.Invitation, bool) {
	id, ok := uuidParam(r, "invitationID")
	if !ok {
		notFound(w)
		return nil, false
	}
	inv, err := s.store.GetInvitation(r.Context(), id)
	if err != nil {
		s.storeError(w, r, err)
		return nil, false
	}
	return inv, true
}

func (s *Server) handleAdminResendInvitation(w http.ResponseWriter, r *http.Request) {
	if inv, ok := s.adminInvitation(w, r); ok {
		s.resendInvitation(w, r, inv)
	}
}

func (s *Server) handleAdminRevokeInvitation(w http.ResponseWriter, r *http.Request) {
	inv, ok := s.adminInvitation(w, r)
	if !ok {
		return
	}
	if err := s.store.RevokeInvitation(r.Context(), inv.ID); err != nil {
		s.storeError(w, r, err)
		return
	}
	s.audit(r, "invitation.revoked", "invitation", inv.ID.String(), &inv.OrganizationID, map[string]interface{}{"email": inv.Email})
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

// --- access requests ---

func (s *Server) handleAdminAccessRequests(w http.ResponseWriter, r *http.Request) {
	list, err := s.store.ListAccessRequests(r.Context(), r.URL.Query().Get("status"))
	if err != nil {
		s.internalError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, list)
}

// handleAdminApproveRequest creates (or reuses) an organisation and invites the requester.
func (s *Server) handleAdminApproveRequest(w http.ResponseWriter, r *http.Request) {
	id, ok := uuidParam(r, "requestID")
	if !ok {
		notFound(w)
		return
	}
	var body struct {
		OrganizationID *uuid.UUID     `json:"organization_id"`
		OrgName        string         `json:"organization_name"`
		Role           models.OrgRole `json:"role"`
		Note           string         `json:"note"`
	}
	if err := readJSON(r, &body); err != nil {
		badRequest(w, "requête invalide")
		return
	}
	req, err := s.store.GetAccessRequest(r.Context(), id)
	if err != nil {
		s.storeError(w, r, err)
		return
	}
	if req.Status != "pending" {
		jsonError(w, http.StatusConflict, "already_handled", "demande déjà traitée")
		return
	}
	var orgID uuid.UUID
	if body.OrganizationID != nil {
		if _, err := s.store.GetOrganization(r.Context(), *body.OrganizationID); err != nil {
			badRequest(w, "organisation inconnue")
			return
		}
		orgID = *body.OrganizationID
	} else {
		name := trimLen(body.OrgName, 120)
		if name == "" {
			name = trimLen(req.Company, 120)
		}
		org, err := s.store.CreateOrganization(r.Context(), name)
		if err != nil {
			s.internalError(w, r, err)
			return
		}
		orgID = org.ID
		s.audit(r, "admin.org_created", "organization", org.ID.String(), &org.ID, map[string]interface{}{"name": name, "from_request": id.String()})
	}
	if body.Role == "" {
		body.Role = models.RoleOwner
	}
	if _, err := s.inviteAndMail(r, orgID, req.Email, body.Role, req.Locale); err != nil && !errors.Is(err, store.ErrInvitationPending) {
		s.invitationError(w, r, err)
		return
	}
	me := userFromCtx(r.Context())
	if err := s.store.DecideAccessRequest(r.Context(), id, "approved", trimLen(body.Note, 1000), &orgID, me.ID); err != nil {
		s.storeError(w, r, err)
		return
	}
	s.audit(r, "access_request.approved", "access_request", id.String(), &orgID, map[string]interface{}{"email": req.Email})
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok", "organization_id": orgID.String()})
}

func (s *Server) handleAdminRejectRequest(w http.ResponseWriter, r *http.Request) {
	id, ok := uuidParam(r, "requestID")
	if !ok {
		notFound(w)
		return
	}
	var body struct {
		Note   string `json:"note"`
		Notify bool   `json:"notify"`
	}
	_ = readJSON(r, &body)
	req, err := s.store.GetAccessRequest(r.Context(), id)
	if err != nil {
		s.storeError(w, r, err)
		return
	}
	me := userFromCtx(r.Context())
	if err := s.store.DecideAccessRequest(r.Context(), id, "rejected", trimLen(body.Note, 1000), nil, me.ID); err != nil {
		if store.IsNoRows(err) {
			jsonError(w, http.StatusConflict, "already_handled", "demande déjà traitée")
			return
		}
		s.internalError(w, r, err)
		return
	}
	if body.Notify {
		lang := langCode(req.Locale)
		s.sendMail(auth.Message{
			To:      req.Email,
			Subject: tr(lang, "Votre demande d'accès à WebCard", "Your WebCard access request"),
			HTML: s.emailLayout(lang, tr(lang, "Demande d'accès", "Access request"),
				tr(lang, "Nous ne pouvons pas donner suite à votre demande pour le moment. WebCard est réservé aux clients de "+s.cfg.LegalCompany+". N'hésitez pas à nous contacter pour en savoir plus.",
					"We cannot follow up on your request at the moment. WebCard is reserved for "+s.cfg.LegalCompany+" clients. Feel free to contact us to learn more."),
				tr(lang, "Nous contacter", "Contact us"), s.cfg.PublicBaseURL+map[string]string{"fr": "/contact", "en": "/en/contact"}[lang], ""),
		}, "access_request_rejected")
	}
	s.audit(r, "access_request.rejected", "access_request", id.String(), nil, map[string]interface{}{"email": req.Email})
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

// --- contact messages ---

func (s *Server) handleAdminMessages(w http.ResponseWriter, r *http.Request) {
	list, err := s.store.ListContactMessages(r.Context(), r.URL.Query().Get("status"))
	if err != nil {
		s.internalError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, list)
}

func (s *Server) handleAdminSetMessage(w http.ResponseWriter, r *http.Request) {
	id, ok := uuidParam(r, "messageID")
	if !ok {
		notFound(w)
		return
	}
	var body struct {
		Status string `json:"status"`
	}
	if err := readJSON(r, &body); err != nil || (body.Status != "new" && body.Status != "handled") {
		badRequest(w, "statut invalide")
		return
	}
	if err := s.store.SetContactMessageStatus(r.Context(), id, body.Status); err != nil {
		s.storeError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

// --- audit log ---

func (s *Server) handleAdminAudit(w http.ResponseWriter, r *http.Request) {
	before, _ := strconv.ParseInt(r.URL.Query().Get("before"), 10, 64)
	list, err := s.store.ListAudit(r.Context(), r.URL.Query().Get("q"), before, 100)
	if err != nil {
		s.internalError(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, list)
}

// --- system ---

func (s *Server) handleAdminSMTPTest(w http.ResponseWriter, r *http.Request) {
	var body struct {
		To string `json:"to"`
	}
	_ = readJSON(r, &body)
	me := userFromCtx(r.Context())
	to := strings.TrimSpace(body.To)
	if to == "" {
		to = me.Email
	}
	if !validEmail(strings.ToLower(to)) {
		jsonError(w, http.StatusBadRequest, "invalid_email", "adresse e-mail invalide")
		return
	}
	if !s.mailer.Configured() {
		jsonError(w, http.StatusBadRequest, "smtp_not_configured", "SMTP non configuré (SMTP_HOST et SMTP_FROM)")
		return
	}
	// Synchronous on purpose: the administrator needs the real SMTP error.
	err := s.mailer.Send(auth.Message{
		To: to, Subject: "Test SMTP WebCard",
		HTML: s.emailLayout("fr", "Test SMTP", "Si vous lisez ce message, l'envoi d'e-mails de WebCard fonctionne.", "Ouvrir WebCard", s.cfg.PublicBaseURL+"/admin", ""),
	})
	s.audit(r, "admin.smtp_test", "system", "smtp", nil, map[string]interface{}{"to": to, "ok": err == nil})
	if err != nil {
		s.log.Error("test SMTP en échec", "to", to, "err", err)
		writeJSON(w, http.StatusBadGateway, map[string]string{"error": err.Error(), "code": "smtp_failed"})
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok", "to": to})
}

func fileExists(p string) bool {
	if p == "" {
		return false
	}
	st, err := os.Stat(p)
	return err == nil && st.Mode().IsRegular()
}

type legacyStatus struct {
	ID               uuid.UUID `json:"id"`
	PublicID         string    `json:"public_id"`
	Name             string    `json:"name"`
	Organization     string    `json:"organization"`
	URL              string    `json:"url"`
	Live             bool      `json:"live"`
	HasOriginal      bool      `json:"has_original_vcard"`
	OriginalReadable bool      `json:"original_readable"`
	Pristine         bool      `json:"vcard_pristine"`
	AvatarOK         bool      `json:"avatar_ok"`
	WelcomeOK        bool      `json:"welcome_ok"`
	Phones           int       `json:"phones"`
	Emails           int       `json:"emails"`
	Addresses        int       `json:"addresses"`
	HasNote          bool      `json:"has_note"`
}

func (s *Server) handleAdminLegacyStatus(w http.ResponseWriter, r *http.Request) {
	cards, err := s.store.ListLegacyCards(r.Context())
	if err != nil {
		s.internalError(w, r, err)
		return
	}
	out := []legacyStatus{}
	for i := range cards {
		c := &cards[i]
		orig := s.readOriginal(c)
		d := carddata.Normalize(carddata.Parse(c.Data), orig)
		st := legacyStatus{
			ID: c.ID, PublicID: c.PublicID, Name: carddata.DisplayName(d), Organization: c.OrganizationName,
			URL: s.cardPublicURL(c), Live: c.Live(), HasOriginal: c.HasOriginal, OriginalReadable: len(orig) > 0,
			Pristine: c.VcardPristine, AvatarOK: c.AvatarPath != nil && fileExists(*c.AvatarPath),
			WelcomeOK: c.WelcomePath != nil && fileExists(*c.WelcomePath),
			Phones:    len(carddata.Phones(d)), Emails: len(carddata.Emails(d)), Addresses: len(carddata.Addresses(d)),
			HasNote: carddata.Str(d, "note") != "",
		}
		out = append(out, st)
	}
	static := map[string]bool{}
	for _, f := range []string{"proxy.pac", "sign.html"} {
		static[f] = fileExists(filepath.Join(s.cfg.LegacyStaticRoot, f))
	}
	writeJSON(w, http.StatusOK, map[string]interface{}{"cards": out, "static_files": static})
}

func (s *Server) handleAdminSystem(w http.ResponseWriter, _ *http.Request) {
	proxies := []string{}
	for _, n := range s.cfg.TrustedProxies {
		proxies = append(proxies, n.String())
	}
	writeJSON(w, http.StatusOK, map[string]interface{}{
		"public_base_url":       s.cfg.PublicBaseURL,
		"smtp_configured":       s.mailer.Configured(),
		"smtp_host":             s.cfg.SMTPHost,
		"smtp_port":             s.cfg.SMTPPort,
		"smtp_tls":              s.cfg.SMTPTLS,
		"smtp_from":             s.cfg.SMTPFrom,
		"notify_email":          s.cfg.NotifyEmail,
		"apple_wallet":          s.cfg.AppleWalletEnabled(),
		"google_wallet":         s.cfg.GoogleWalletEnabled(),
		"trusted_proxies":       proxies,
		"max_upload_bytes":      s.cfg.MaxUploadBytes,
		"max_csv_import_rows":   s.cfg.MaxCSVImportRows,
		"rate_limit_auth":       s.cfg.RateLimitAuthPerMin,
		"rate_limit_forms":      s.cfg.RateLimitFormsPerHour,
		"rate_limit_leads":      s.cfg.RateLimitLeadsPerHour,
		"session_ttl":           s.cfg.SessionTTL.String(),
		"magic_link_ttl":        s.cfg.MagicLinkTTL.String(),
		"invitation_ttl":        s.cfg.InvitationTTL.String(),
		"frame_ancestors_embed": s.cfg.FrameAncestorsEmbed,
		"legacy_static_root":    s.cfg.LegacyStaticRoot,
	})
}
