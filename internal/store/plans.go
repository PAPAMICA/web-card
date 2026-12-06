package store

import (
	"context"
	"fmt"

	"github.com/google/uuid"
)

type Plan struct {
	ID       string `json:"id"`
	Name     string `json:"name"`
	MaxCards int    `json:"max_cards"`
}

type OrgQuota struct {
	Plan       Plan `json:"plan"`
	CardCount  int  `json:"card_count"`
	MaxCards   int  `json:"max_cards"`
	CanCreate  bool `json:"can_create"`
}

func (s *Store) GetPlan(ctx context.Context, planID string) (Plan, error) {
	var p Plan
	err := s.pool.QueryRow(ctx, `SELECT id, name, max_cards FROM plans WHERE id = $1`, planID).
		Scan(&p.ID, &p.Name, &p.MaxCards)
	return p, err
}

func (s *Store) CountOrgCards(ctx context.Context, orgID uuid.UUID) (int, error) {
	var n int
	err := s.pool.QueryRow(ctx, `SELECT count(*) FROM contact_cards WHERE organization_id = $1`, orgID).Scan(&n)
	return n, err
}

func (s *Store) OrgQuota(ctx context.Context, orgID uuid.UUID) (OrgQuota, error) {
	var planID string
	err := s.pool.QueryRow(ctx, `SELECT plan_id FROM organizations WHERE id = $1`, orgID).Scan(&planID)
	if err != nil {
		return OrgQuota{}, err
	}
	plan, err := s.GetPlan(ctx, planID)
	if err != nil {
		return OrgQuota{}, err
	}
	count, err := s.CountOrgCards(ctx, orgID)
	if err != nil {
		return OrgQuota{}, err
	}
	return OrgQuota{
		Plan:      plan,
		CardCount: count,
		MaxCards:  plan.MaxCards,
		CanCreate: count < plan.MaxCards,
	}, nil
}

func (s *Store) SetOrgPlan(ctx context.Context, orgID uuid.UUID, planID string) error {
	ct, err := s.pool.Exec(ctx, `UPDATE organizations SET plan_id = $2, updated_at = now() WHERE id = $1`, orgID, planID)
	if err != nil {
		return err
	}
	if ct.RowsAffected() == 0 {
		return fmt.Errorf("organisation introuvable")
	}
	return nil
}

var ErrQuotaExceeded = fmt.Errorf("quota de fiches atteint")

func (s *Store) ListPlans(ctx context.Context) ([]Plan, error) {
	rows, err := s.pool.Query(ctx, `SELECT id, name, max_cards FROM plans ORDER BY max_cards`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []Plan
	for rows.Next() {
		var p Plan
		if err := rows.Scan(&p.ID, &p.Name, &p.MaxCards); err != nil {
			return nil, err
		}
		out = append(out, p)
	}
	return out, rows.Err()
}