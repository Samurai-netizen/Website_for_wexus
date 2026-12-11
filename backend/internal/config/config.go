// Package config читает настройки API из переменных окружения.
// Секреты (пароли, токены, соль) в коде и репозитории не хранятся.
package config

import (
	"errors"
	"os"
	"strconv"
	"time"
)

type Config struct {
	Addr          string        // адрес HTTP-сервера, например :8080
	DatabaseURL   string        // строка подключения PostgreSQL
	AdminEmail    string        // e-mail администратора, создаваемого при первом запуске
	AdminPassword string        // его пароль (только из окружения)
	IPHashSalt    string        // соль для хеширования IP-адресов
	CookieSecure  bool          // флаг Secure у cookie сессии (true за HTTPS)
	TrustProxy    bool          // брать IP клиента из X-Real-IP (за Nginx)
	SessionTTL    time.Duration // срок жизни сессии администратора
	DedupWindow   time.Duration // окно защиты от повторных заявок с одного e-mail

	TelegramToken   string // токен бота для уведомлений (необязательно)
	TelegramChatID  string // чат для уведомлений (необязательно)
	TelegramAPIBase string // адрес Bot API, переопределяется в тестах
}

func Load() (Config, error) {
	c := Config{
		Addr:            env("API_ADDR", ":8080"),
		DatabaseURL:     os.Getenv("DATABASE_URL"),
		AdminEmail:      os.Getenv("ADMIN_EMAIL"),
		AdminPassword:   os.Getenv("ADMIN_PASSWORD"),
		IPHashSalt:      os.Getenv("IP_HASH_SALT"),
		CookieSecure:    envBool("COOKIE_SECURE", false),
		TrustProxy:      envBool("TRUST_PROXY", false),
		SessionTTL:      envDuration("SESSION_TTL", 12*time.Hour),
		DedupWindow:     envDuration("DEDUP_WINDOW", 24*time.Hour),
		TelegramToken:   os.Getenv("TELEGRAM_BOT_TOKEN"),
		TelegramChatID:  os.Getenv("TELEGRAM_CHAT_ID"),
		TelegramAPIBase: env("TELEGRAM_API_BASE", "https://api.telegram.org"),
	}
	if c.DatabaseURL == "" {
		return c, errors.New("DATABASE_URL не задан")
	}
	if len(c.IPHashSalt) < 16 {
		return c, errors.New("IP_HASH_SALT должен быть не короче 16 символов")
	}
	if c.AdminPassword != "" && len(c.AdminPassword) < 10 {
		return c, errors.New("ADMIN_PASSWORD должен быть не короче 10 символов")
	}
	return c, nil
}

func env(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}

func envBool(key string, def bool) bool {
	if b, err := strconv.ParseBool(os.Getenv(key)); err == nil {
		return b
	}
	return def
}

func envDuration(key string, def time.Duration) time.Duration {
	if d, err := time.ParseDuration(os.Getenv(key)); err == nil && d > 0 {
		return d
	}
	return def
}
