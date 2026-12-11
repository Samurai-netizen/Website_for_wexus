package domain

import (
	"net/mail"
	"regexp"
	"strings"
	"time"
	"unicode/utf8"
)

// Ограничения полей заявки; совпадают с ограничениями в схеме БД и на клиенте.
const (
	MaxNameLen    = 80
	MaxEmailLen   = 120
	MaxCommentLen = 1000
	MaxNoteLen    = 2000
	// ConsentVersion — версия текста согласия на обработку персональных данных,
	// которая показывается на сайте. Сохраняется вместе с заявкой.
	ConsentVersion = "2026-11-v2"
)

// Request — заявка на тестирование прототипа.
type Request struct {
	ID             int64     `json:"id"`
	Name           string    `json:"name"`
	Email          string    `json:"email"`
	Segment        *string   `json:"segment"`
	SegmentTitle   *string   `json:"segmentTitle"`
	Comment        string    `json:"comment"`
	Status         Status    `json:"status"`
	AdminNote      string    `json:"adminNote"`
	ConsentAt      time.Time `json:"consentAt"`
	ConsentVersion string    `json:"consentVersion"`
	UTMSource      *string   `json:"utmSource"`
	CreatedAt      time.Time `json:"createdAt"`
	UpdatedAt      time.Time `json:"updatedAt"`
}

// StatusLogEntry — запись журнала изменения статуса заявки.
type StatusLogEntry struct {
	ID         int64     `json:"id"`
	FromStatus *Status   `json:"fromStatus"`
	ToStatus   Status    `json:"toStatus"`
	Note       string    `json:"note"`
	ChangedBy  *string   `json:"changedBy"`
	ChangedAt  time.Time `json:"changedAt"`
}

// CreateRequestInput — данные формы заявки с публичного сайта.
type CreateRequestInput struct {
	Name           string `json:"name"`
	Email          string `json:"email"`
	Segment        string `json:"segment"`
	Comment        string `json:"comment"`
	Consent        bool   `json:"consent"`
	ConsentVersion string `json:"consentVersion"`
	UTMSource      string `json:"utmSource"`
	// Website — скрытое поле-ловушка (honeypot). Человек его не видит и не заполняет.
	Website string `json:"website"`
}

// FieldErrors — ошибки валидации по полям формы.
type FieldErrors map[string]string

// emailRe — упрощённая проверка формата: локальная часть, @, домен с точкой.
var emailRe = regexp.MustCompile(`^[^\s@]+@[^\s@]+\.[^\s@]{2,}$`)

// Normalize обрезает пробелы и приводит e-mail к нижнему регистру.
func (in *CreateRequestInput) Normalize() {
	in.Name = strings.Join(strings.Fields(in.Name), " ")
	in.Email = strings.ToLower(strings.TrimSpace(in.Email))
	in.Segment = strings.TrimSpace(in.Segment)
	in.Comment = strings.TrimSpace(in.Comment)
	in.UTMSource = strings.TrimSpace(in.UTMSource)
	if utf8.RuneCountInString(in.UTMSource) > 100 {
		in.UTMSource = string([]rune(in.UTMSource)[:100])
	}
	if in.ConsentVersion == "" {
		in.ConsentVersion = ConsentVersion
	}
}

// Validate проверяет заявку. validSegment сообщает, есть ли код сценария в справочнике.
func (in CreateRequestInput) Validate(validSegment func(string) bool) FieldErrors {
	errs := FieldErrors{}
	switch n := utf8.RuneCountInString(in.Name); {
	case n == 0:
		errs["name"] = "Укажи имя"
	case n > MaxNameLen:
		errs["name"] = "Имя длиннее 80 символов"
	}
	if msg := ValidateEmail(in.Email); msg != "" {
		errs["email"] = msg
	}
	if in.Segment != "" && (validSegment == nil || !validSegment(in.Segment)) {
		errs["segment"] = "Выбери вариант из списка"
	}
	if utf8.RuneCountInString(in.Comment) > MaxCommentLen {
		errs["comment"] = "Не больше 1000 символов"
	}
	if !in.Consent {
		errs["consent"] = "Нужно согласие на обработку персональных данных"
	}
	if in.ConsentVersion != ConsentVersion {
		errs["consentVersion"] = "Текст согласия обновился, обнови страницу"
	}
	return errs
}

// ValidateEmail возвращает текст ошибки или пустую строку.
func ValidateEmail(email string) string {
	switch {
	case email == "":
		return "Укажи e-mail"
	case utf8.RuneCountInString(email) > MaxEmailLen:
		return "E-mail длиннее 120 символов"
	case !emailRe.MatchString(email):
		return "Проверь формат e-mail: name@example.ru"
	}
	if addr, err := mail.ParseAddress(email); err != nil || addr.Address != email {
		return "Проверь формат e-mail: name@example.ru"
	}
	return ""
}
