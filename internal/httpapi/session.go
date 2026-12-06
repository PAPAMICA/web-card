package httpapi

import (
	"context"
	"net/http"
	"time"

	"github.com/google/uuid"

	"github.com/PAPAMICA/web-card/internal/auth"
	"github.com/PAPAMICA/web-card/internal/models"
)

const sessionCookie = "webcard_session"

type ctxKey int

const userCtxKey ctxKey = 1

func (s *Server) setSession(w http.ResponseWriter, userID uuid.UUID) error {
	token, err := auth.RandomToken(32)
	if err != nil {
		return err
	}
	hash := auth.HashToken(token)
	exp := time.Now().Add(s.cfg.SessionTTL)
	if err := s.store.CreateSession(context.Background(), userID, hash, exp); err != nil {
		return err
	}
	http.SetCookie(w, &http.Cookie{
		Name:     sessionCookie,
		Value:    token,
		Path:     "/",
		HttpOnly: true,
		Secure:   s.secureCookie(),
		SameSite: http.SameSiteLaxMode,
		Expires:  exp,
	})
	return nil
}

func (s *Server) clearSession(w http.ResponseWriter, r *http.Request) {
	c, err := r.Cookie(sessionCookie)
	if err == nil {
		_ = s.store.DeleteSession(r.Context(), auth.HashToken(c.Value))
	}
	http.SetCookie(w, &http.Cookie{
		Name:     sessionCookie,
		Value:    "",
		Path:     "/",
		HttpOnly: true,
		Secure:   s.secureCookie(),
		MaxAge:   -1,
	})
}

func (s *Server) currentUser(r *http.Request) (*models.User, error) {
	c, err := r.Cookie(sessionCookie)
	if err != nil {
		return nil, err
	}
	id, err := s.store.GetSessionUserID(r.Context(), auth.HashToken(c.Value))
	if err != nil {
		return nil, err
	}
	return s.store.GetUserByID(r.Context(), id)
}

func withUser(ctx context.Context, u *models.User) context.Context {
	return context.WithValue(ctx, userCtxKey, u)
}

func userFromCtx(ctx context.Context) *models.User {
	u, _ := ctx.Value(userCtxKey).(*models.User)
	return u
}

func (s *Server) requireAuth(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		u, err := s.currentUser(r)
		if err != nil {
			writeJSON(w, http.StatusUnauthorized, map[string]string{"error": "non authentifié"})
			return
		}
		next.ServeHTTP(w, r.WithContext(withUser(r.Context(), u)))
	})
}

func (s *Server) requireSuperAdmin(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		u := userFromCtx(r.Context())
		if u == nil || !u.IsSuperAdmin {
			writeJSON(w, http.StatusForbidden, map[string]string{"error": "réservé aux administrateurs"})
			return
		}
		next.ServeHTTP(w, r)
	})
}

func (s *Server) secureCookie() bool {
	return s.secureOK
}