package identity

import (
	"context"
	"github.com/google/uuid"
	"net/http"
	"strings"

	"github.com/go-chi/chi/v5"

	"hambaa/internal/platform/apperr"
	"hambaa/internal/platform/httpx"
)

type ctxKey struct{}

// UserFrom returns the signed-in user, or nil for anonymous visitors.
func UserFrom(ctx context.Context) *User {
	u, _ := ctx.Value(ctxKey{}).(*User)
	return u
}

func bearerToken(r *http.Request) string {
	h := r.Header.Get("Authorization")
	if token, ok := strings.CutPrefix(h, "Bearer "); ok {
		return strings.TrimSpace(token)
	}
	return ""
}

// Middleware attaches the user for a valid bearer token. Invalid tokens are
// treated as anonymous; endpoints that need a user use RequireRole.
func (s *Service) Middleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		token := bearerToken(r)
		if token == "" {
			next.ServeHTTP(w, r)
			return
		}
		user, err := s.Authenticate(r.Context(), token)
		if err != nil {
			httpx.WriteError(w, r, err)
			return
		}
		if user != nil {
			r = r.WithContext(context.WithValue(r.Context(), ctxKey{}, user))
		}
		next.ServeHTTP(w, r)
	})
}

func RequireRole(min Role) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			user := UserFrom(r.Context())
			if user == nil {
				httpx.WriteError(w, r, apperr.New(apperr.Unauthorized, "sign_in_required", "sign in to continue"))
				return
			}
			if !user.Role.AtLeast(min) {
				httpx.WriteError(w, r, apperr.New(apperr.Forbidden, "forbidden", "you do not have permission for this"))
				return
			}
			next.ServeHTTP(w, r)
		})
	}
}

func (s *Service) Routes(r chi.Router) {
	authLimit := httpx.RateLimit(10, 5)
	r.With(authLimit).Post("/auth/register", s.handleRegister)
	r.With(authLimit).Post("/auth/login", s.handleLogin)
	r.Post("/auth/logout", s.handleLogout)
	r.With(RequireRole(RoleContributor)).Get("/me", s.handleMe)

	r.Group(func(r chi.Router) {
		r.Use(RequireRole(RoleAdmin))
		r.Get("/admin/users", s.handleListUsers)
		r.Post("/admin/users/{id}/status", s.handleSetStatus)
		r.Post("/admin/users/{id}/role", s.handleSetRole)
	})
}

func (s *Service) handleListUsers(w http.ResponseWriter, r *http.Request) {
	users, next, err := s.ListUsers(r.Context(), r.URL.Query().Get("q"), r.URL.Query().Get("cursor"))
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	httpx.NoStore(w)
	httpx.WriteJSON(w, http.StatusOK, map[string]any{"items": users, "next_cursor": next})
}

func accountID(r *http.Request) (uuid.UUID, error) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		return uuid.Nil, apperr.NotFoundf("account not found")
	}
	return id, nil
}

func (s *Service) handleSetStatus(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Status string `json:"status"`
		Reason string `json:"reason"`
	}
	id, err := accountID(r)
	if err == nil {
		err = httpx.Decode(w, r, &in)
	}
	if err == nil {
		err = s.SetStatus(r.Context(), UserFrom(r.Context()), id, in.Status, in.Reason)
	}
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (s *Service) handleSetRole(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Role Role `json:"role"`
	}
	id, err := accountID(r)
	if err == nil {
		err = httpx.Decode(w, r, &in)
	}
	if err == nil {
		err = s.ChangeRole(r.Context(), UserFrom(r.Context()), id, in.Role)
	}
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (s *Service) handleRegister(w http.ResponseWriter, r *http.Request) {
	var in RegisterInput
	if err := httpx.Decode(w, r, &in); err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	session, err := s.Register(r.Context(), in)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	httpx.NoStore(w)
	httpx.WriteJSON(w, http.StatusCreated, session)
}

func (s *Service) handleLogin(w http.ResponseWriter, r *http.Request) {
	var in struct {
		Email    string `json:"email"`
		Password string `json:"password"`
	}
	if err := httpx.Decode(w, r, &in); err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	session, err := s.Login(r.Context(), in.Email, in.Password)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	httpx.NoStore(w)
	httpx.WriteJSON(w, http.StatusOK, session)
}

func (s *Service) handleLogout(w http.ResponseWriter, r *http.Request) {
	if token := bearerToken(r); token != "" {
		if err := s.Logout(r.Context(), token); err != nil {
			httpx.WriteError(w, r, err)
			return
		}
	}
	w.WriteHeader(http.StatusNoContent)
}

func (s *Service) handleMe(w http.ResponseWriter, r *http.Request) {
	httpx.NoStore(w)
	httpx.WriteJSON(w, http.StatusOK, UserFrom(r.Context()))
}
