package notify

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// FR-11: уведомление уходит в Bot API и не содержит e-mail заявителя.
func TestTelegram(t *testing.T) {
	var got map[string]string
	var path string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		path = r.URL.Path
		_ = json.NewDecoder(r.Body).Decode(&got)
		w.WriteHeader(http.StatusOK)
	}))
	defer srv.Close()

	n := Telegram{Token: "TEST", ChatID: "42", APIBase: srv.URL}
	if err := n.NewRequest(context.Background(), 7, "media"); err != nil {
		t.Fatal(err)
	}
	if path != "/botTEST/sendMessage" || got["chat_id"] != "42" || !strings.Contains(got["text"], "№7") {
		t.Fatalf("неверный запрос: %s %v", path, got)
	}
	if strings.Contains(got["text"], "@") {
		t.Fatal("в уведомлении не должно быть e-mail")
	}
}

func TestTelegramError(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusUnauthorized)
	}))
	defer srv.Close()
	n := Telegram{Token: "BAD", ChatID: "1", APIBase: srv.URL}
	if err := n.NewRequest(context.Background(), 1, ""); err == nil {
		t.Fatal("ожидалась ошибка при ответе 401")
	}
}
