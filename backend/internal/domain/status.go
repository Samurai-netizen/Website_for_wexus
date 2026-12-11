// Package domain содержит модели предметной области и правила,
// не зависящие от HTTP и базы данных: статусы заявки, переходы, валидацию.
package domain

// Status — статус заявки на тестирование прототипа.
type Status string

const (
	StatusNew       Status = "new"
	StatusContacted Status = "contacted"
	StatusInvited   Status = "invited"
	StatusRejected  Status = "rejected"
	StatusArchived  Status = "archived"
)

// AllStatuses — справочник статусов в порядке воронки.
var AllStatuses = []Status{StatusNew, StatusContacted, StatusInvited, StatusRejected, StatusArchived}

// StatusTitle — подписи статусов для интерфейса и CSV.
var StatusTitle = map[Status]string{
	StatusNew:       "Новая",
	StatusContacted: "Связались",
	StatusInvited:   "Приглашён на тест",
	StatusRejected:  "Отклонена",
	StatusArchived:  "В архиве",
}

// transitions задаёт допустимые переходы (диаграмма состояний заявки).
var transitions = map[Status][]Status{
	StatusNew:       {StatusContacted, StatusRejected, StatusArchived},
	StatusContacted: {StatusInvited, StatusRejected, StatusArchived},
	StatusInvited:   {StatusArchived},
	StatusRejected:  {StatusNew, StatusArchived},
	StatusArchived:  {StatusNew},
}

// ParseStatus проверяет, что строка входит в справочник статусов.
func ParseStatus(s string) (Status, bool) {
	for _, st := range AllStatuses {
		if string(st) == s {
			return st, true
		}
	}
	return "", false
}

// CanTransition сообщает, разрешён ли переход from → to.
// Переход в тот же статус не считается изменением и запрещён.
func CanTransition(from, to Status) bool {
	for _, t := range transitions[from] {
		if t == to {
			return true
		}
	}
	return false
}

// NextStatuses возвращает статусы, в которые можно перевести заявку.
func NextStatuses(from Status) []Status {
	out := make([]Status, len(transitions[from]))
	copy(out, transitions[from])
	return out
}
