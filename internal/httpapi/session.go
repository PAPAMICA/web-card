package httpapi

import (
	"context"
	"net/http"
	"time"

	"github.com/PAPAMICA/web-card/internal/auth"
	cmw "github.com/PAPAMICA/web-card/internal/middleware"
	"github.com/PAPAMICA/web-card/internal/models"
)

const sessionCookie = "webcard_session"

type ctxKey int

const (
	userCtxKey ctxKey = iota + 1
	sessionHashCtxKey
)

func (s *Server) setSession(w http.ResponseWriter, r *http.Request, u *models.User) error {
	token, err := auth.RandomToken(32)
	if err != nil {
		return err
	}
	exp := time.Now().Add(s.cfg.SessionTTL)
	if err := s.store.CreateSession(r.Context(), u.ID, auth.HashToken(token), exp, r.UserAgent(), cmw.ClientIP(r)); err != nil {
		return err
	}
	s.store.TouchLogin(r.Context(), u.ID)
	http.SetCookie(w, &http.Cookie{
		Name:     sessionCookie,
		Value:    token,
		Path:     "/",
		HttpOnly: true,
		Secure:   s.secure,
		SameSite: http.SameSiteLaxMode,
		Expires:  exp,
	})
	return nil
}

func (s *Server) clearSession(w http.ResponseWriter, r *http.Request) {
	if c, err := r.Cookie(sessionCookie); err == nil {
		_ = s.store.DeleteSession(r.Context(), auth.HashToken(c.Value))
	}
	http.SetCookie(w, &http.Cookie{
		Name: sessionCookie, Value: "", Path: "/", HttpOnly: true, Secure: s.secure,
		SameSite: http.SameSiteLaxMode, MaxAge: -1,
	})
}

func (s *Server) currentUser(r *http.Request) (*models.User, string, error) {
	c, err := r.Cookie(sessionCookie)
	if err != nil || c.Value == "" {
		return nil, "", http.ErrNoCookie
	}
	hash := auth.HashToken(c.Value)
	u, err := s.store.GetSessionUser(r.Context(), hash)
	return u, hash, err
}

func userFromCtx(ctx context.Context) *models.User {
	u, _ := ctx.Value(userCtxKey).(*models.User)
	return u
}

func sessionHashFromCtx(ctx context.Context) string {
	h, _ := ctx.Value(sessionHashCtxKey).(string)
	return h
}

func (s *Server) requireAuth(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		u, hash, err := s.currentUser(r)
		if err != nil {
			jsonError(w, http.StatusUnauthorized, "unauthenticated", "non authentifié")
			return
		}
		ctx := context.WithValue(r.Context(), userCtxKey, u)
		ctx = context.WithValue(ctx, sessionHashCtxKey, hash)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

func (s *Server) requireSuperAdmin(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		u := userFromCtx(r.Context())
		if u == nil || !u.IsSuperAdmin {
			forbidden(w)
			return
		}
		next.ServeHTTP(w, r)
	})
}

func withUserCtx(ctx context.Context, u *models.User) context.Context {
	return context.WithValue(ctx, userCtxKey, u)
}
