package session

import (
	"context"
	"net/http"
	"time"

	"citizen_archive/internal/cache"
	"citizen_archive/internal/config"
	"citizen_archive/internal/db"
	"citizen_archive/internal/models"
)

type ctxKey int

const userCtxKey ctxKey = 1

type Middleware struct {
	cache *cache.KV
	users *db.Users
}

func NewMiddleware(cache *cache.KV, users *db.Users) *Middleware {
	return &Middleware{cache: cache, users: users}
}

func (m *Middleware) Wrap(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		user := m.userFromRequest(r)
		ctx := context.WithValue(r.Context(), userCtxKey, user)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

func (m *Middleware) userFromRequest(r *http.Request) *models.User {
	cookie, err := r.Cookie(config.SessionCookie)
	if err != nil || cookie.Value == "" {
		return nil
	}
	data, err := m.cache.GetSession(cookie.Value)
	if err != nil || data == nil {
		return nil
	}
	if data.ExpiresAt > 0 && time.Now().Unix() > data.ExpiresAt {
		return nil
	}
	user, err := m.users.ByID(data.UserID)
	if err != nil || user == nil {
		return nil
	}
	return user
}

func UserFromContext(ctx context.Context) *models.User {
	user, _ := ctx.Value(userCtxKey).(*models.User)
	return user
}

func RequireUser(w http.ResponseWriter, r *http.Request) (*models.User, bool) {
	user := UserFromContext(r.Context())
	if user == nil {
		w.Header().Set("Content-Type", "text/plain")
		w.WriteHeader(http.StatusUnauthorized)
		w.Write([]byte("sign in required"))
		return nil, false
	}
	return user, true
}
