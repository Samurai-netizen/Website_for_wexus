package domain

import (
	"strings"
	"testing"
)

func validInput() CreateRequestInput {
	return CreateRequestInput{Name: "Анна", Email: "anna@example.ru", Consent: true, ConsentVersion: ConsentVersion}
}

func TestValidate_OK(t *testing.T) {
	in := validInput()
	in.Normalize()
	if errs := in.Validate(nil); len(errs) != 0 {
		t.Fatalf("ожидалось без ошибок, получено %v", errs)
	}
}

func TestValidate_Errors(t *testing.T) {
	cases := []struct {
		name  string
		mod   func(*CreateRequestInput)
		field string
	}{
		{"пустое имя", func(i *CreateRequestInput) { i.Name = "   " }, "name"},
		{"длинное имя", func(i *CreateRequestInput) { i.Name = strings.Repeat("я", 81) }, "name"},
		{"пустой e-mail", func(i *CreateRequestInput) { i.Email = "" }, "email"},
		{"e-mail без домена", func(i *CreateRequestInput) { i.Email = "abc@" }, "email"},
		{"e-mail без точки", func(i *CreateRequestInput) { i.Email = "abc@mail" }, "email"},
		{"e-mail с пробелом", func(i *CreateRequestInput) { i.Email = "a b@mail.ru" }, "email"},
		{"длинный e-mail", func(i *CreateRequestInput) { i.Email = strings.Repeat("a", 116) + "@x.ru" }, "email"},
		{"нет согласия", func(i *CreateRequestInput) { i.Consent = false }, "consent"},
		{"старая версия согласия", func(i *CreateRequestInput) { i.ConsentVersion = "2020-01" }, "consentVersion"},
		{"длинный комментарий", func(i *CreateRequestInput) { i.Comment = strings.Repeat("x", 1001) }, "comment"},
		{"неизвестный сценарий", func(i *CreateRequestInput) { i.Segment = "zzz" }, "segment"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			in := validInput()
			c.mod(&in)
			in.Normalize()
			errs := in.Validate(func(code string) bool { return code == "media" })
			if _, ok := errs[c.field]; !ok {
				t.Fatalf("ожидалась ошибка в поле %q, получено %v", c.field, errs)
			}
		})
	}
}

func TestNormalize(t *testing.T) {
	in := CreateRequestInput{Name: "  Анна   Петрова ", Email: " Anna@Example.RU "}
	in.Normalize()
	if in.Name != "Анна Петрова" || in.Email != "anna@example.ru" || in.ConsentVersion != ConsentVersion {
		t.Fatalf("нормализация: %+v", in)
	}
}

func TestTransitions(t *testing.T) {
	allowed := [][2]Status{
		{StatusNew, StatusContacted}, {StatusContacted, StatusInvited},
		{StatusNew, StatusRejected}, {StatusRejected, StatusNew}, {StatusArchived, StatusNew},
	}
	for _, p := range allowed {
		if !CanTransition(p[0], p[1]) {
			t.Errorf("%s → %s должен быть разрешён", p[0], p[1])
		}
	}
	denied := [][2]Status{
		{StatusNew, StatusInvited}, {StatusContacted, StatusNew}, {StatusInvited, StatusNew}, {StatusNew, StatusNew},
	}
	for _, p := range denied {
		if CanTransition(p[0], p[1]) {
			t.Errorf("%s → %s должен быть запрещён", p[0], p[1])
		}
	}
	if _, ok := ParseStatus("foo"); ok {
		t.Error("статус foo не должен проходить проверку")
	}
}

func TestCalcSettingsValidate(t *testing.T) {
	ok := CalcSettings{DefaultFee: 299, FeeStep: 10, DefaultPrice: 7990, PriceStep: 500,
		Terms: []int{1, 2, 3, 5, 7, 10}, DefaultTerm: 5, MaxTermYears: 10}
	if errs := ok.Validate(); len(errs) != 0 {
		t.Fatalf("корректные настройки отклонены: %v", errs)
	}
	bad := ok
	bad.Terms = []int{5, 3}
	bad.DefaultTerm = 7
	errs := bad.Validate()
	if errs["terms"] == "" || errs["defaultTerm"] == "" {
		t.Fatalf("ожидались ошибки terms и defaultTerm: %v", errs)
	}
}

func validKinds() []StorageKind {
	return []StorageKind{
		{Code: "flash", Label: "Флешка", Connection: "USB-C", Note: ""},
		{Code: " phone ", Label: " Телефон ", Connection: "", Note: ""},
	}
}

// T-24 (FR-05): список накопителей проверяется перед сохранением настроек.
func TestValidateStorageKinds(t *testing.T) {
	ok := validKinds()
	if msg := ValidateStorageKinds(ok); msg != "" {
		t.Fatalf("ожидалось без ошибок, получено %q", msg)
	}
	if ok[1].Code != "phone" || ok[1].Label != "Телефон" {
		t.Fatalf("пробелы не обрезаны: %+v", ok[1])
	}
	cases := map[string]func([]StorageKind) []StorageKind{
		"пустой список":     func(k []StorageKind) []StorageKind { return nil },
		"неизвестный тип":   func(k []StorageKind) []StorageKind { k[0].Code = "floppy"; return k },
		"повтор типа":       func(k []StorageKind) []StorageKind { k[1].Code = "flash"; return k },
		"пустая подпись":    func(k []StorageKind) []StorageKind { k[0].Label = "  "; return k },
		"длинная подпись":   func(k []StorageKind) []StorageKind { k[0].Label = strings.Repeat("я", 25); return k },
		"длинное пояснение": func(k []StorageKind) []StorageKind { k[0].Note = strings.Repeat("я", 201); return k },
		"больше четырёх": func(k []StorageKind) []StorageKind {
			return append(k, StorageKind{Code: "ssd", Label: "SSD"}, StorageKind{Code: "hdd", Label: "HDD"}, StorageKind{Code: "ssd", Label: "SSD"})
		},
	}
	for name, mod := range cases {
		t.Run(name, func(t *testing.T) {
			if msg := ValidateStorageKinds(mod(validKinds())); msg == "" {
				t.Fatal("ожидалась ошибка")
			}
		})
	}
}
