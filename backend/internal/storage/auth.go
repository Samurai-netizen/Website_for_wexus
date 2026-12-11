package storage

import (
	"context"
	"time"
)

type Admin struct {
	ID           int64
	Email        string
	PasswordHash string
}

// EnsureAdmin создаёт администратора, если такого e-mail ещё нет.
// Пароль уже должен быть захеширован (bcrypt).
func (s *Store) EnsureAdmin(ctx context.Context, email, hash string) (created bool, err error) {
	tag, err := s.pool.Exec(ctx, `
		INSERT INTO admin_user (email, password_hash) VALUES ($1, $2)
		ON CONFLICT ((lower(email))) DO NOTHING`, email, hash)
	if err != nil {
		return false, err
	}
	return tag.RowsAffected() == 1, nil
}

func (s *Store) AdminByEmail(ctx context.Context, email string) (Admin, error) {
	var a Admin
	err := s.pool.QueryRow(ctx,
		`SELECT id, email, password_hash FROM admin_user WHERE lower(email) = lower($1)`, email).
		Scan(&a.ID, &a.Email, &a.PasswordHash)
	return a, notFound(err)
}

type Session struct {
	ID        int64
	AdminID   int64
	Email     string
	CSRFToken string
	ExpiresAt time.Time
}

func (s *Store) CreateSession(ctx context.Context, adminID int64, tokenHash []byte, csrf string, expires time.Time) error {
	_, err := s.pool.Exec(ctx, `
		INSERT INTO session (user_id, token_hash, csrf_token, expires_at) VALUES ($1, $2, $3, $4)`,
		adminID, tokenHash, csrf, expires)
	return err
}

// SessionByTokenHash возвращает действующую (не истёкшую) сессию.
func (s *Store) SessionByTokenHash(ctx context.Context, tokenHash []byte) (Session, error) {
	var ss Session
	err := s.pool.QueryRow(ctx, `
		SELECT s.id, s.user_id, u.email, s.csrf_token, s.expires_at
		FROM session s JOIN admin_user u ON u.id = s.user_id
		WHERE s.token_hash = $1 AND s.expires_at > now()`, tokenHash).
		Scan(&ss.ID, &ss.AdminID, &ss.Email, &ss.CSRFToken, &ss.ExpiresAt)
	return ss, notFound(err)
}

func (s *Store) DeleteSession(ctx context.Context, tokenHash []byte) error {
	_, err := s.pool.Exec(ctx, `DELETE FROM session WHERE token_hash = $1`, tokenHash)
	return err
}

// DeleteExpiredSessions чистит истёкшие сессии (вызывается периодически).
func (s *Store) DeleteExpiredSessions(ctx context.Context) (int64, error) {
	tag, err := s.pool.Exec(ctx, `DELETE FROM session WHERE expires_at <= now()`)
	return tag.RowsAffected(), err
}
