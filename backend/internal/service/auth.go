package service

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"time"

	"golang.org/x/crypto/bcrypt"

	"wexus/backend/internal/storage"
)

// ErrInvalidCredentials — неверный e-mail или пароль (без уточнения, что именно).
var ErrInvalidCredentials = errors.New("invalid credentials")

type Auth struct {
	Store      *storage.Store
	SessionTTL time.Duration
	Now        func() time.Time
}

// dummyHash используется, когда e-mail не найден: bcrypt всё равно выполняется,
// и по времени ответа нельзя понять, существует ли такой администратор.
var dummyHash, _ = bcrypt.GenerateFromPassword([]byte("wexus-timing-equalizer"), bcrypt.DefaultCost)

// HashPassword хеширует пароль bcrypt (cost 12).
func HashPassword(pw string) (string, error) {
	h, err := bcrypt.GenerateFromPassword([]byte(pw), 12)
	return string(h), err
}

// LoginResult — данные новой сессии.
type LoginResult struct {
	Token     string // уходит в HttpOnly-cookie
	CSRFToken string // отдаётся клиенту в теле ответа
	Email     string
	ExpiresAt time.Time
}

func (a *Auth) Login(ctx context.Context, email, password string) (LoginResult, error) {
	admin, err := a.Store.AdminByEmail(ctx, email)
	if errors.Is(err, storage.ErrNotFound) {
		_ = bcrypt.CompareHashAndPassword(dummyHash, []byte(password))
		return LoginResult{}, ErrInvalidCredentials
	}
	if err != nil {
		return LoginResult{}, err
	}
	if bcrypt.CompareHashAndPassword([]byte(admin.PasswordHash), []byte(password)) != nil {
		return LoginResult{}, ErrInvalidCredentials
	}
	token, csrf := randomToken(), randomToken()
	expires := a.Now().Add(a.SessionTTL)
	if err := a.Store.CreateSession(ctx, admin.ID, TokenHash(token), csrf, expires); err != nil {
		return LoginResult{}, err
	}
	return LoginResult{Token: token, CSRFToken: csrf, Email: admin.Email, ExpiresAt: expires}, nil
}

// Session находит действующую сессию по токену из cookie.
func (a *Auth) Session(ctx context.Context, token string) (storage.Session, error) {
	if token == "" {
		return storage.Session{}, storage.ErrNotFound
	}
	return a.Store.SessionByTokenHash(ctx, TokenHash(token))
}

func (a *Auth) Logout(ctx context.Context, token string) error {
	return a.Store.DeleteSession(ctx, TokenHash(token))
}

// TokenHash — в БД хранится только SHA-256 токена: утечка таблицы session
// не даёт войти в админ-панель.
func TokenHash(token string) []byte {
	h := sha256.Sum256([]byte(token))
	return h[:]
}

func randomToken() string {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		panic(err) // crypto/rand не должен отказывать
	}
	return base64.RawURLEncoding.EncodeToString(b)
}
