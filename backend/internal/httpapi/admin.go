package httpapi

import (
	"encoding/csv"
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"wexus/backend/internal/domain"
	"wexus/backend/internal/storage"
)

func parseID(w http.ResponseWriter, r *http.Request) (int64, bool) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil || id <= 0 {
		writeError(w, http.StatusNotFound, "not_found", "Заявка не найдена")
		return 0, false
	}
	return id, true
}

// filterFromQuery разбирает параметры списка; неверные значения → ошибки по полям.
func filterFromQuery(r *http.Request) (storage.ListFilter, domain.FieldErrors) {
	q := r.URL.Query()
	f := storage.ListFilter{
		Status: q.Get("status"), Segment: q.Get("segment"), Query: q.Get("q"),
		Sort: q.Get("sort"), Page: 1, PerPage: 20,
	}
	errs := domain.FieldErrors{}
	if f.Status != "" {
		if _, ok := domain.ParseStatus(f.Status); !ok {
			errs["status"] = "Неизвестный статус"
		}
	}
	if utf8.RuneCountInString(f.Query) > 100 {
		errs["q"] = "Слишком длинный запрос"
	}
	if v := q.Get("page"); v != "" {
		n, err := strconv.Atoi(v)
		if err != nil || n < 1 || n > 100000 {
			errs["page"] = "Номер страницы — целое число от 1"
		} else {
			f.Page = n
		}
	}
	if v := q.Get("per_page"); v != "" {
		n, err := strconv.Atoi(v)
		if err != nil || n < 1 || n > 100 {
			errs["per_page"] = "От 1 до 100"
		} else {
			f.PerPage = n
		}
	}
	return f, errs
}

// GET /api/admin/requests (FR-07).
func (s *Server) handleListRequests(w http.ResponseWriter, r *http.Request) {
	f, errs := filterFromQuery(r)
	if len(errs) > 0 {
		writeValidation(w, errs)
		return
	}
	items, total, err := s.store.ListRequests(r.Context(), f)
	if err != nil {
		s.internal(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"items": items, "total": total, "page": f.Page, "perPage": f.PerPage,
	})
}

// GET /api/admin/requests/{id} — карточка заявки с журналом и допустимыми переходами.
func (s *Server) handleGetRequest(w http.ResponseWriter, r *http.Request) {
	id, ok := parseID(w, r)
	if !ok {
		return
	}
	req, log, err := s.store.GetRequest(r.Context(), id)
	if errors.Is(err, storage.ErrNotFound) {
		writeError(w, http.StatusNotFound, "not_found", "Заявка не найдена")
		return
	}
	if err != nil {
		s.internal(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"request": req, "log": log, "nextStatuses": domain.NextStatuses(req.Status),
	})
}

type updateInput struct {
	Status *string `json:"status"`
	Note   *string `json:"note"`
}

// PATCH /api/admin/requests/{id} — смена статуса и заметки (FR-08).
func (s *Server) handleUpdateRequest(w http.ResponseWriter, r *http.Request) {
	id, ok := parseID(w, r)
	if !ok {
		return
	}
	var in updateInput
	if !decodeJSON(w, r, &in, 8<<10) {
		return
	}
	errs := domain.FieldErrors{}
	var st *domain.Status
	if in.Status != nil {
		v, ok := domain.ParseStatus(*in.Status)
		if !ok {
			errs["status"] = "Статус должен быть из справочника"
		}
		st = &v
	}
	if in.Note != nil {
		n := strings.TrimSpace(*in.Note)
		if utf8.RuneCountInString(n) > domain.MaxNoteLen {
			errs["note"] = "Не больше 2000 символов"
		}
		in.Note = &n
	}
	if in.Status == nil && in.Note == nil {
		errs["status"] = "Нужно передать status и/или note"
	}
	if len(errs) > 0 {
		writeValidation(w, errs)
		return
	}
	err := s.store.UpdateRequest(r.Context(), id, sessionFrom(r).AdminID, st, in.Note)
	var bad storage.ErrBadTransition
	switch {
	case errors.Is(err, storage.ErrNotFound):
		writeError(w, http.StatusNotFound, "not_found", "Заявка не найдена")
		return
	case errors.As(err, &bad):
		writeError(w, http.StatusConflict, "bad_transition", fmt.Sprintf(
			"Из статуса «%s» нельзя перейти в «%s»", domain.StatusTitle[bad.From], domain.StatusTitle[bad.To]))
		return
	case err != nil:
		s.internal(w, r, err)
		return
	}
	s.handleGetRequest(w, r)
}

// DELETE /api/admin/requests/{id} — удаление персональных данных (FR-12).
func (s *Server) handleDeleteRequest(w http.ResponseWriter, r *http.Request) {
	id, ok := parseID(w, r)
	if !ok {
		return
	}
	err := s.store.DeleteRequest(r.Context(), id, sessionFrom(r).AdminID)
	if errors.Is(err, storage.ErrNotFound) {
		writeError(w, http.StatusNotFound, "not_found", "Заявка не найдена")
		return
	}
	if err != nil {
		s.internal(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// GET /api/admin/stats?days=30 (FR-09).
func (s *Server) handleStats(w http.ResponseWriter, r *http.Request) {
	days := 30
	if v := r.URL.Query().Get("days"); v != "" {
		n, err := strconv.Atoi(v)
		if err != nil || n < 1 || n > 365 {
			writeValidation(w, domain.FieldErrors{"days": "От 1 до 365"})
			return
		}
		days = n
	}
	st, err := s.store.Stats(r.Context(), days)
	if err != nil {
		s.internal(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, st)
}

// csvSafe защищает от CSV-инъекции: значение, начинающееся с = + - @,
// Excel может выполнить как формулу, поэтому перед ним ставится апостроф.
func csvSafe(v string) string {
	if v != "" && strings.ContainsRune("=+-@\t\r", rune(v[0])) {
		return "'" + v
	}
	return v
}

// GET /api/admin/requests.csv — выгрузка с теми же фильтрами, что и список (FR-10).
func (s *Server) handleExportCSV(w http.ResponseWriter, r *http.Request) {
	f, errs := filterFromQuery(r)
	if len(errs) > 0 {
		writeValidation(w, errs)
		return
	}
	w.Header().Set("Content-Type", "text/csv; charset=utf-8")
	w.Header().Set("Content-Disposition",
		fmt.Sprintf(`attachment; filename="wexus-requests-%s.csv"`, time.Now().Format("2006-01-02")))
	_, _ = w.Write([]byte{0xEF, 0xBB, 0xBF}) // BOM: Excel распознаёт UTF-8
	cw := csv.NewWriter(w)
	cw.Comma = ';' // разделитель для русской локали Excel
	_ = cw.Write([]string{"№", "Дата", "Имя", "E-mail", "Сценарий", "Комментарий", "Статус", "Заметка", "Источник"})
	msk := time.FixedZone("MSK", 3*3600)
	err := s.store.EachRequest(r.Context(), f, func(q domain.Request) error {
		seg, utm := "", ""
		if q.SegmentTitle != nil {
			seg = *q.SegmentTitle
		}
		if q.UTMSource != nil {
			utm = *q.UTMSource
		}
		return cw.Write([]string{
			strconv.FormatInt(q.ID, 10), q.CreatedAt.In(msk).Format("02.01.2006 15:04"),
			csvSafe(q.Name), csvSafe(q.Email), seg, csvSafe(q.Comment),
			domain.StatusTitle[q.Status], csvSafe(q.AdminNote), csvSafe(utm),
		})
	})
	cw.Flush()
	if err != nil {
		s.log.Error("csv export", "err", err)
	}
}

// GET /api/admin/settings
func (s *Server) handleGetSettings(w http.ResponseWriter, r *http.Request) {
	cfg, err := s.store.PublicConfig(r.Context())
	if err != nil {
		s.internal(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, storage.SiteSettings{Calc: cfg.Calc, StorageKinds: cfg.StorageKinds, Specs: cfg.Specs})
}

// PUT /api/admin/settings — изменения сразу видны на сайте без пересборки (FR-05).
func (s *Server) handlePutSettings(w http.ResponseWriter, r *http.Request) {
	var in storage.SiteSettings
	if !decodeJSON(w, r, &in, 32<<10) {
		return
	}
	errs := in.Calc.Validate()
	if msg := domain.ValidateStorageKinds(in.StorageKinds); msg != "" {
		errs["storageKinds"] = msg
	}
	if len(in.Specs) > 20 {
		errs["specs"] = "Не больше 20 характеристик"
	}
	for i, sp := range in.Specs {
		sp.Label, sp.Value = strings.TrimSpace(sp.Label), strings.TrimSpace(sp.Value)
		in.Specs[i] = sp
		if sp.Label == "" || sp.Value == "" || utf8.RuneCountInString(sp.Label) > 80 || utf8.RuneCountInString(sp.Value) > 200 {
			errs["specs"] = fmt.Sprintf("Характеристика №%d: заполни название (до 80) и значение (до 200)", i+1)
			break
		}
	}
	if len(errs) > 0 {
		writeValidation(w, errs)
		return
	}
	if err := s.store.SaveSettings(r.Context(), sessionFrom(r).AdminID, in); err != nil {
		s.internal(w, r, err)
		return
	}
	s.handleGetSettings(w, r)
}
