// Package notify отправляет администратору уведомление о новой заявке.
// Если Telegram не настроен, используется «пустой» уведомитель, который только пишет в лог.
package notify

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
	"time"
)

type Notifier interface {
	NewRequest(ctx context.Context, id int64, segment string) error
}

// Log — уведомитель по умолчанию.
type Log struct{ L *slog.Logger }

func (n Log) NewRequest(_ context.Context, id int64, segment string) error {
	n.L.Info("новая заявка", "id", id, "segment", segment)
	return nil
}

// Telegram отправляет сообщение через Bot API. Персональные данные заявителя
// (имя, e-mail) в сообщение не включаются: во внешний сервис уходят только номер
// заявки и сценарий, а подробности администратор смотрит в панели.
type Telegram struct {
	Token, ChatID, APIBase string
	Client                 *http.Client
}

func (t Telegram) NewRequest(ctx context.Context, id int64, segment string) error {
	if segment == "" {
		segment = "не указан"
	}
	body, _ := json.Marshal(map[string]string{
		"chat_id": t.ChatID,
		"text":    fmt.Sprintf("WEXUS: новая заявка №%d. Сценарий: %s. Подробности — в панели администратора.", id, segment),
	})
	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodPost,
		fmt.Sprintf("%s/bot%s/sendMessage", t.APIBase, t.Token), bytes.NewReader(body))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	c := t.Client
	if c == nil {
		c = http.DefaultClient
	}
	resp, err := c.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("telegram: статус %d", resp.StatusCode)
	}
	return nil
}
