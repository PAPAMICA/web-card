package httpapi

import (
	"net/http"

	"github.com/google/uuid"

	"github.com/PAPAMICA/web-card/internal/models"
)

// orgAccess describes what the current user may do in an organisation.
type orgAccess struct {
	Role       models.OrgRole
	Member     bool
	SuperAdmin bool
}

// ManageCards: create/edit/delete every card of the organisation.
func (a orgAccess) ManageCards() bool {
	return a.SuperAdmin || a.Role == models.RoleOwner || a.Role == models.RoleEditor
}

// ManageOrg: members, invitations, brand template, webhook.
func (a orgAccess) ManageOrg() bool { return a.SuperAdmin || a.Role == models.RoleOwner }

func (a orgAccess) Any() bool { return a.SuperAdmin || a.Member }

func (s *Server) orgAccessFor(r *http.Request, orgID uuid.UUID) (orgAccess, error) {
	u := userFromCtx(r.Context())
	acc := orgAccess{SuperAdmin: u != nil && u.IsSuperAdmin}
	if u == nil {
		return acc, nil
	}
	role, ok, err := s.store.UserOrgRole(r.Context(), orgID, u.ID)
	if err != nil {
		return acc, err
	}
	acc.Role, acc.Member = role, ok
	return acc, nil
}

// loadOrg resolves {orgID} and checks access; it writes the error response itself.
func (s *Server) loadOrg(w http.ResponseWriter, r *http.Request, need func(orgAccess) bool) (uuid.UUID, orgAccess, bool) {
	orgID, ok := uuidParam(r, "orgID")
	if !ok {
		notFound(w)
		return uuid.Nil, orgAccess{}, false
	}
	acc, err := s.orgAccessFor(r, orgID)
	if err != nil {
		s.internalError(w, r, err)
		return uuid.Nil, acc, false
	}
	if !acc.Any() {
		notFound(w)
		return uuid.Nil, acc, false
	}
	if need != nil && !need(acc) {
		forbidden(w)
		return uuid.Nil, acc, false
	}
	return orgID, acc, true
}

func canEditCard(u *models.User, acc orgAccess, c *models.ContactCard) bool {
	if acc.ManageCards() {
		return true
	}
	return acc.Member && c.OwnerUserID != nil && u != nil && *c.OwnerUserID == u.ID
}

// loadCard resolves {cardID} for the current user. Cards the user cannot edit are
// reported as not found so that IDs cannot be probed.
func (s *Server) loadCard(w http.ResponseWriter, r *http.Request) (*models.ContactCard, orgAccess, bool) {
	cardID, ok := uuidParam(r, "cardID")
	if !ok {
		notFound(w)
		return nil, orgAccess{}, false
	}
	c, err := s.store.GetCard(r.Context(), cardID)
	if err != nil {
		s.storeError(w, r, err)
		return nil, orgAccess{}, false
	}
	acc, err := s.orgAccessFor(r, c.OrganizationID)
	if err != nil {
		s.internalError(w, r, err)
		return nil, acc, false
	}
	u := userFromCtx(r.Context())
	if !canEditCard(u, acc, c) || (c.DeletedAt != nil && !acc.SuperAdmin) {
		notFound(w)
		return nil, acc, false
	}
	return c, acc, true
}
