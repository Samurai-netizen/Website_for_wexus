package domain

import (
	"fmt"
	"strings"
	"unicode/utf8"
)

// Segment — элемент справочника сценариев использования.
type Segment struct {
	Code  string `json:"code"`
	Title string `json:"title"`
}

// StorageKind — тип накопителя, который пользователь подключает к WEXUS.
// Code выбирает рисунок на чертеже сайта, поэтому допустим только из StorageCodes.
type StorageKind struct {
	Code       string `json:"code"`
	Label      string `json:"label"`
	Connection string `json:"connection"` // как подключается
	Note       string `json:"note"`       // чем удобен и что учесть
}

// StorageCodes — известные типы накопителей (совпадает с CHECK в таблице storage_kind).
var StorageCodes = map[string]bool{"flash": true, "ssd": true, "hdd": true, "phone": true}

// Spec — строка таблицы характеристик.
type Spec struct {
	Label       string `json:"label"`
	Value       string `json:"value"`
	Preliminary bool   `json:"preliminary"` // значение предварительное и будет уточняться
}

// CalcSettings — значения калькулятора окупаемости по умолчанию.
type CalcSettings struct {
	DefaultFee   int   `json:"defaultFee"`
	FeeStep      int   `json:"feeStep"`
	DefaultPrice int   `json:"defaultPrice"`
	PriceStep    int   `json:"priceStep"`
	Terms        []int `json:"terms"`
	DefaultTerm  int   `json:"defaultTerm"`
	MaxTermYears int   `json:"maxTermYears"`
}

// PublicConfig — всё, что публичный сайт получает с сервера при загрузке.
type PublicConfig struct {
	Calc           CalcSettings  `json:"calc"`
	StorageKinds   []StorageKind `json:"storageKinds"`
	Specs          []Spec        `json:"specs"`
	Segments       []Segment     `json:"segments"`
	ConsentVersion string        `json:"consentVersion"`
}

// Validate проверяет настройки калькулятора перед сохранением.
func (c CalcSettings) Validate() FieldErrors {
	errs := FieldErrors{}
	if c.DefaultFee < 0 || c.DefaultFee > 100000 {
		errs["defaultFee"] = "От 0 до 100 000 ₽"
	}
	if c.FeeStep <= 0 || c.FeeStep > 10000 {
		errs["feeStep"] = "От 1 до 10 000 ₽"
	}
	if c.DefaultPrice <= 0 || c.DefaultPrice > 1000000 {
		errs["defaultPrice"] = "От 1 до 1 000 000 ₽"
	}
	if c.PriceStep <= 0 || c.PriceStep > 100000 {
		errs["priceStep"] = "От 1 до 100 000 ₽"
	}
	if c.MaxTermYears < 1 || c.MaxTermYears > 30 {
		errs["maxTermYears"] = "От 1 до 30 лет"
	}
	if len(c.Terms) == 0 || len(c.Terms) > 12 {
		errs["terms"] = "От 1 до 12 вариантов срока"
	} else {
		prev := 0
		for _, t := range c.Terms {
			if t <= prev || t > c.MaxTermYears {
				errs["terms"] = fmt.Sprintf("Сроки по возрастанию, от 1 до %d лет", c.MaxTermYears)
				break
			}
			prev = t
		}
	}
	found := false
	for _, t := range c.Terms {
		if t == c.DefaultTerm {
			found = true
		}
	}
	if !found {
		errs["defaultTerm"] = "Срок по умолчанию должен быть в списке сроков"
	}
	return errs
}

// ValidateStorageKinds нормализует и проверяет список накопителей перед сохранением.
// Возвращает текст ошибки или пустую строку.
func ValidateStorageKinds(kinds []StorageKind) string {
	if len(kinds) == 0 || len(kinds) > len(StorageCodes) {
		return fmt.Sprintf("От 1 до %d типов накопителей", len(StorageCodes))
	}
	seen := map[string]bool{}
	for i := range kinds {
		k := &kinds[i]
		k.Code = strings.TrimSpace(k.Code)
		k.Label = strings.TrimSpace(k.Label)
		k.Connection = strings.TrimSpace(k.Connection)
		k.Note = strings.TrimSpace(k.Note)
		if !StorageCodes[k.Code] || seen[k.Code] {
			return fmt.Sprintf("Накопитель №%d: тип должен быть flash, ssd, hdd или phone и не повторяться", i+1)
		}
		if k.Label == "" || utf8.RuneCountInString(k.Label) > 24 ||
			utf8.RuneCountInString(k.Connection) > 160 || utf8.RuneCountInString(k.Note) > 200 {
			return fmt.Sprintf("Накопитель №%d: подпись до 24 символов, подключение до 160, пояснение до 200", i+1)
		}
		seen[k.Code] = true
	}
	return ""
}
