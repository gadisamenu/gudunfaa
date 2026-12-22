// Package identity owns accounts, roles and sessions (module M1, feature F18).
package identity

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"net/mail"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"

	"hambaa/internal/audit"
	"hambaa/internal/identity/identitydb"
	"hambaa/internal/platform/apperr"
	"hambaa/internal/platform/db"
)

type Role string

const (
	RoleContributor Role = "contributor"
	RoleReviewer    Role = "reviewer"
	RoleAdmin       Role = "admin"
)

var roleRank = map[Role]int{RoleContributor: 1, RoleReviewer: 2, RoleAdmin: 3}

func (r Role) Valid() bool           { return roleRank[r] > 0 }
func (r Role) AtLeast(min Role) bool { return roleRank[r] >= roleRank[min] }

type User struct {
	ID          uuid.UUID `json:"id"`
	Email       string    `json:"email"`
	DisplayName string    `json:"display_name"`
	Role        Role      `json:"role"`
	CreatedAt   time.Time `json:"created_at"`
}

const sessionTTL = 30 * 24 * time.Hour

type Service struct {
	pool  *pgxpool.Pool
	q     *identitydb.Queries
	audit *audit.Service
	// Compared against on unknown emails so login timing doesn't reveal which accounts exist.
	dummyHash string
}

func NewService(pool *pgxpool.Pool, aud *audit.Service) (*Service, error) {
	dummy, err := hashPassword("not-a-real-password")
	if err != nil {
		return nil, err
	}
	return &Service{pool: pool, q: identitydb.New(pool), audit: aud, dummyHash: dummy}, nil
}

// Actor is how the user appears in the audit log.
func (u *User) Actor() audit.Actor {
	if u == nil {
		return audit.System
	}
	id := u.ID
	return audit.Actor{ID: &id, Name: u.DisplayName}
}

type RegisterInput struct {
	Email       string `json:"email"`
	DisplayName string `json:"display_name"`
	Password    string `json:"password"`
}

// Register creates a contributor account and signs it in.
func (s *Service) Register(ctx context.Context, in RegisterInput) (Session, error) {
	email := normalizeEmail(in.Email)
	if _, err := mail.ParseAddress(email); err != nil || strings.ContainsAny(email, " <>") {
		return Session{}, apperr.Invalidf("invalid_email", "email address is not valid")
	}
	name := strings.TrimSpace(in.DisplayName)
	if n := utf8.RuneCountInString(name); n < 1 || n > 80 {
		return Session{}, apperr.Invalidf("invalid_display_name", "display name must be 1 to 80 characters")
	}
	if n := utf8.RuneCountInString(in.Password); n < 10 || n > 200 {
		return Session{}, apperr.Invalidf("weak_password", "password must be 10 to 200 characters")
	}

	hash, err := hashPassword(in.Password)
	if err != nil {
		return Session{}, err
	}
	id, err := uuid.NewV7()
	if err != nil {
		return Session{}, err
	}
	row, err := s.q.CreateUser(ctx, identitydb.CreateUserParams{
		ID: id, Email: email, DisplayName: name, PasswordHash: hash, Role: string(RoleContributor),
	})
	if db.IsUniqueViolation(err) {
		return Session{}, apperr.New(apperr.Conflict, "email_taken", "an account with this email already exists")
	}
	if err != nil {
		return Session{}, err
	}
	return s.startSession(ctx, User{ID: row.ID, Email: row.Email, DisplayName: row.DisplayName, Role: Role(row.Role), CreatedAt: row.CreatedAt})
}

type Session struct {
	Token     string    `json:"token"`
	ExpiresAt time.Time `json:"expires_at"`
	User      User      `json:"user"`
}

func (s *Service) Login(ctx context.Context, email, password string) (Session, error) {
	invalid := apperr.New(apperr.Unauthorized, "invalid_credentials", "email or password is incorrect")

	row, err := s.q.GetUserByEmail(ctx, normalizeEmail(email))
	if db.IsNoRows(err) {
		_, _ = verifyPassword(password, s.dummyHash)
		return Session{}, invalid
	}
	if err != nil {
		return Session{}, err
	}
	ok, err := verifyPassword(password, row.PasswordHash)
	if err != nil {
		return Session{}, err
	}
	if !ok {
		return Session{}, invalid
	}
	if row.Status != "active" {
		return Session{}, apperr.New(apperr.Forbidden, "account_blocked", "this account is blocked")
	}

	return s.startSession(ctx, User{ID: row.ID, Email: row.Email, DisplayName: row.DisplayName, Role: Role(row.Role), CreatedAt: row.CreatedAt})
}

func (s *Service) startSession(ctx context.Context, user User) (Session, error) {
	token, hash, err := newToken()
	if err != nil {
		return Session{}, err
	}
	expires := time.Now().Add(sessionTTL).UTC()
	if err := s.q.CreateSession(ctx, identitydb.CreateSessionParams{TokenHash: hash, UserID: user.ID, ExpiresAt: expires}); err != nil {
		return Session{}, err
	}
	return Session{Token: token, ExpiresAt: expires, User: user}, nil
}

func (s *Service) Logout(ctx context.Context, token string) error {
	return s.q.DeleteSession(ctx, hashToken(token))
}

// Authenticate returns nil (and no error) for unknown or expired tokens.
func (s *Service) Authenticate(ctx context.Context, token string) (*User, error) {
	row, err := s.q.GetSessionUser(ctx, hashToken(token))
	if db.IsNoRows(err) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &User{ID: row.ID, Email: row.Email, DisplayName: row.DisplayName, Role: Role(row.Role), CreatedAt: row.CreatedAt}, nil
}

func (s *Service) SetRole(ctx context.Context, email string, role Role) error {
	if !role.Valid() {
		return apperr.Invalidf("invalid_role", "role must be contributor, reviewer or admin")
	}
	n, err := s.q.SetUserRole(ctx, identitydb.SetUserRoleParams{Email: normalizeEmail(email), Role: string(role)})
	if err != nil {
		return err
	}
	if n == 0 {
		return apperr.NotFoundf("no account with email %s", email)
	}
	return nil
}

func (s *Service) DeleteExpiredSessions(ctx context.Context) (int64, error) {
	return s.q.DeleteExpiredSessions(ctx)
}

func normalizeEmail(e string) string { return strings.ToLower(strings.TrimSpace(e)) }

func newToken() (token string, hash []byte, err error) {
	raw := make([]byte, 32)
	if _, err := rand.Read(raw); err != nil {
		return "", nil, err
	}
	token = base64.RawURLEncoding.EncodeToString(raw)
	return token, hashToken(token), nil
}

func hashToken(token string) []byte {
	sum := sha256.Sum256([]byte(token))
	return sum[:]
}
