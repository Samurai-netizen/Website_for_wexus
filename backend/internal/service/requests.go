// Package service — бизнес-логика между HTTP-обработчиками и хранилищем.
package service

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"log/slog"
	"time"

	"wexus/backend/internal/domain"
	"wexus/backend/internal/notify"
	"wexus/backend/internal/storage"
)

type Requests struct {
	Store       *storage.Store
	Notifier    notify.Notifier
	Log         *slog.Logger
	IPHashSalt  string
	DedupWindow time.Duration
	Now         func() time.Time
}

// CreateOutcome — результат отправки формы.
type CreateOutcome string

const (
	Created   CreateOutcome = "created"   // заявка сохранена
	Duplicate CreateOutcome = "duplicate" // такая заявка уже есть, новая запись не создана
	Trapped   CreateOutcome = "trapped"   // сработала ловушка для ботов, ничего не сохранено
)

// Meta — данные о запросе, которые не вводит пользователь.
type Meta struct {
	IP        string
	UserAgent string
}

// Create валидирует и сохраняет заявку. Возвращает ошибки по полям, если данные неверны.
func (s *Requests) Create(ctx context.Context, in domain.CreateRequestInput, m Meta) (CreateOutcome, int64, domain.FieldErrors, error) {
	in.Normalize()
	if in.Website != "" {
		s.Log.Warn("заявка отброшена ловушкой honeypot")
		return Trapped, 0, nil, nil
	}

	var segErr error
	errs := in.Validate(func(code string) bool {
		ok, err := s.Store.SegmentExists(ctx, code)
		if err != nil {
			segErr = err
		}
		return ok
	})
	if segErr != nil {
		return "", 0, nil, segErr
	}
	if len(errs) > 0 {
		return "", 0, errs, nil
	}

	now := s.Now()
	ua := m.UserAgent
	if len([]rune(ua)) > 300 {
		ua = string([]rune(ua)[:300])
	}
	// Проверка повтора и вставка выполняются атомарно (FR-03): одновременные отправки
	// с одним e-mail не создают несколько записей.
	id, created, err := s.Store.CreateRequestUnique(ctx, storage.NewRequest{
		Name: in.Name, Email: in.Email, Segment: in.Segment, Comment: in.Comment,
		ConsentVersion: in.ConsentVersion, ConsentAt: now,
		IPHash: HashIP(s.IPHashSalt, m.IP), UserAgent: ua, UTMSource: in.UTMSource,
	}, now.Add(-s.DedupWindow))
	if err != nil {
		return "", 0, nil, err
	}
	if !created {
		return Duplicate, id, nil, nil
	}

	// Уведомление отправляется в фоне: ошибка Telegram не должна ломать отправку формы.
	// В уведомление уходят только номер заявки и сценарий: имя и e-mail — персональные
	// данные и во внешний сервис не передаются (152-ФЗ).
	go func(id int64, seg string) {
		nctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
		defer cancel()
		if err := s.Notifier.NewRequest(nctx, id, seg); err != nil {
			s.Log.Error("уведомление о заявке не отправлено", "id", id, "err", err)
		}
	}(id, in.Segment)

	return Created, id, nil, nil
}

// HashIP возвращает SHA-256(соль + IP) в hex. Сам IP-адрес в БД не хранится.
func HashIP(salt, ip string) string {
	sum := sha256.Sum256([]byte(salt + "|" + ip))
	return hex.EncodeToString(sum[:])
}
