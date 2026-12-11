package storage

import (
	"context"
	"encoding/json"
	"fmt"
	"sort"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"

	"wexus/backend/internal/domain"
)

// NewRequest — данные для вставки заявки.
type NewRequest struct {
	Name, Email, Segment, Comment string
	ConsentVersion                string
	ConsentAt                     time.Time
	IPHash, UserAgent, UTMSource  string
}

const requestColumns = `
	r.id, r.name, r.email, s.code, s.title, r.comment, r.status, r.admin_note,
	r.consent_at, r.consent_text_version, r.utm_source, r.created_at, r.updated_at`

func scanRequest(row pgx.Row) (domain.Request, error) {
	var r domain.Request
	err := row.Scan(&r.ID, &r.Name, &r.Email, &r.Segment, &r.SegmentTitle, &r.Comment,
		&r.Status, &r.AdminNote, &r.ConsentAt, &r.ConsentVersion, &r.UTMSource,
		&r.CreatedAt, &r.UpdatedAt)
	return r, err
}

func nullIfEmpty(s string) any {
	if s == "" {
		return nil
	}
	return s
}

// CreateRequest сохраняет заявку со статусом new и первой записью в журнале.
func (s *Store) CreateRequest(ctx context.Context, in NewRequest) (int64, error) {
	var id int64
	err := s.inTx(ctx, func(tx pgx.Tx) error {
		err := tx.QueryRow(ctx, `
			INSERT INTO request (name, email, segment_id, comment, consent_at,
			                     consent_text_version, ip_hash, user_agent, utm_source)
			VALUES ($1, $2, (SELECT id FROM segment WHERE code = $3), $4, $5, $6, $7, $8, $9)
			RETURNING id`,
			in.Name, in.Email, nullIfEmpty(in.Segment), in.Comment, in.ConsentAt,
			in.ConsentVersion, in.IPHash, in.UserAgent, nullIfEmpty(in.UTMSource),
		).Scan(&id)
		if err != nil {
			return err
		}
		_, err = tx.Exec(ctx, `
			INSERT INTO request_status_log (request_id, from_status, to_status, note)
			VALUES ($1, NULL, 'new', 'Заявка отправлена с сайта')`, id)
		return err
	})
	if err == nil {
		s.invalidateStats()
	}
	return id, err
}

// CreateRequestUnique атомарно проверяет повтор по e-mail за окно since и сохраняет заявку.
// Транзакционная advisory-блокировка по хешу e-mail выстраивает одновременные отправки
// с одним адресом в очередь: вторая видит запись первой и не создаёт дубль.
// Возвращает id новой или уже существующей заявки и признак created.
func (s *Store) CreateRequestUnique(ctx context.Context, in NewRequest, since time.Time) (int64, bool, error) {
	var id int64
	created := false
	err := s.inTx(ctx, func(tx pgx.Tx) error {
		if _, err := tx.Exec(ctx, `SELECT pg_advisory_xact_lock(hashtextextended(lower($1), 0))`, in.Email); err != nil {
			return err
		}
		err := tx.QueryRow(ctx, `
			SELECT id FROM request
			WHERE lower(email) = lower($1) AND created_at >= $2
			ORDER BY created_at DESC LIMIT 1`, in.Email, since).Scan(&id)
		if err == nil {
			return nil // повтор: ничего не вставляем
		}
		if notFound(err) != ErrNotFound {
			return err
		}
		if err := tx.QueryRow(ctx, `
			INSERT INTO request (name, email, segment_id, comment, consent_at,
			                     consent_text_version, ip_hash, user_agent, utm_source)
			VALUES ($1, $2, (SELECT id FROM segment WHERE code = $3), $4, $5, $6, $7, $8, $9)
			RETURNING id`,
			in.Name, in.Email, nullIfEmpty(in.Segment), in.Comment, in.ConsentAt,
			in.ConsentVersion, in.IPHash, in.UserAgent, nullIfEmpty(in.UTMSource),
		).Scan(&id); err != nil {
			return err
		}
		created = true
		_, err = tx.Exec(ctx, `
			INSERT INTO request_status_log (request_id, from_status, to_status, note)
			VALUES ($1, NULL, 'new', 'Заявка отправлена с сайта')`, id)
		return err
	})
	if err == nil && created {
		s.invalidateStats()
	}
	return id, created, err
}

// FindRecentByEmail ищет заявку с тем же e-mail, созданную после since.
func (s *Store) FindRecentByEmail(ctx context.Context, email string, since time.Time) (int64, bool, error) {
	var id int64
	err := s.pool.QueryRow(ctx, `
		SELECT id FROM request
		WHERE lower(email) = lower($1) AND created_at >= $2
		ORDER BY created_at DESC LIMIT 1`, email, since).Scan(&id)
	if err != nil {
		if notFound(err) == ErrNotFound {
			return 0, false, nil
		}
		return 0, false, err
	}
	return id, true, nil
}

// SegmentExists проверяет код сценария по справочнику.
func (s *Store) SegmentExists(ctx context.Context, code string) (bool, error) {
	var ok bool
	err := s.pool.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM segment WHERE code = $1)`, code).Scan(&ok)
	return ok, err
}

// ListFilter — параметры списка заявок в админ-панели.
type ListFilter struct {
	Status  string // пусто — все статусы
	Segment string // пусто — все сценарии
	Query   string // поиск по имени и e-mail
	Sort    string // created_at, -created_at, name, -name, status
	Page    int    // с 1
	PerPage int
}

// sortColumns — белый список сортировок: имя колонки не берётся из запроса напрямую.
var sortColumns = map[string]string{
	"created_at":  "r.created_at ASC, r.id ASC",
	"-created_at": "r.created_at DESC, r.id DESC",
	"name":        "lower(r.name) ASC, r.id ASC",
	"-name":       "lower(r.name) DESC, r.id DESC",
	"status":      "r.status ASC, r.created_at DESC",
}

// escapeLike экранирует спецсимволы шаблона LIKE.
func escapeLike(s string) string {
	r := strings.NewReplacer(`\`, `\\`, `%`, `\%`, `_`, `\_`)
	return r.Replace(s)
}

func (f ListFilter) where() (string, []any) {
	var conds []string
	var args []any
	add := func(cond string, v any) {
		args = append(args, v)
		conds = append(conds, fmt.Sprintf(cond, len(args)))
	}
	if f.Status != "" {
		add("r.status = $%d", f.Status)
	}
	if f.Segment != "" {
		add("s.code = $%d", f.Segment)
	}
	if q := strings.TrimSpace(f.Query); q != "" {
		add(`(r.name ILIKE $%[1]d OR r.email ILIKE $%[1]d)`, "%"+escapeLike(q)+"%")
	}
	if len(conds) == 0 {
		return "", args
	}
	return "WHERE " + strings.Join(conds, " AND "), args
}

// ListRequests возвращает страницу заявок и общее число подходящих записей.
func (s *Store) ListRequests(ctx context.Context, f ListFilter) ([]domain.Request, int, error) {
	order, ok := sortColumns[f.Sort]
	if !ok {
		order = sortColumns["-created_at"]
	}
	where, args := f.where()

	var total int
	if err := s.pool.QueryRow(ctx,
		`SELECT count(*) FROM request r LEFT JOIN segment s ON s.id = r.segment_id `+where,
		args...).Scan(&total); err != nil {
		return nil, 0, err
	}

	args = append(args, f.PerPage, (f.Page-1)*f.PerPage)
	q := fmt.Sprintf(`SELECT %s FROM request r LEFT JOIN segment s ON s.id = r.segment_id %s
		ORDER BY %s LIMIT $%d OFFSET $%d`, requestColumns, where, order, len(args)-1, len(args))
	rows, err := s.pool.Query(ctx, q, args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()
	items := []domain.Request{}
	for rows.Next() {
		r, err := scanRequest(rows)
		if err != nil {
			return nil, 0, err
		}
		items = append(items, r)
	}
	return items, total, rows.Err()
}

// EachRequest проходит по всем заявкам фильтра (для экспорта CSV без загрузки всего в память).
func (s *Store) EachRequest(ctx context.Context, f ListFilter, fn func(domain.Request) error) error {
	where, args := f.where()
	rows, err := s.pool.Query(ctx, fmt.Sprintf(
		`SELECT %s FROM request r LEFT JOIN segment s ON s.id = r.segment_id %s ORDER BY r.created_at DESC, r.id DESC`,
		requestColumns, where), args...)
	if err != nil {
		return err
	}
	defer rows.Close()
	for rows.Next() {
		r, err := scanRequest(rows)
		if err != nil {
			return err
		}
		if err := fn(r); err != nil {
			return err
		}
	}
	return rows.Err()
}

// GetRequest возвращает заявку с журналом изменений.
func (s *Store) GetRequest(ctx context.Context, id int64) (domain.Request, []domain.StatusLogEntry, error) {
	r, err := scanRequest(s.pool.QueryRow(ctx, `SELECT `+requestColumns+`
		FROM request r LEFT JOIN segment s ON s.id = r.segment_id WHERE r.id = $1`, id))
	if err != nil {
		return r, nil, notFound(err)
	}
	rows, err := s.pool.Query(ctx, `
		SELECT l.id, l.from_status, l.to_status, l.note, u.email, l.changed_at
		FROM request_status_log l LEFT JOIN admin_user u ON u.id = l.changed_by
		WHERE l.request_id = $1 ORDER BY l.changed_at, l.id`, id)
	if err != nil {
		return r, nil, err
	}
	defer rows.Close()
	log := []domain.StatusLogEntry{}
	for rows.Next() {
		var e domain.StatusLogEntry
		if err := rows.Scan(&e.ID, &e.FromStatus, &e.ToStatus, &e.Note, &e.ChangedBy, &e.ChangedAt); err != nil {
			return r, nil, err
		}
		log = append(log, e)
	}
	return r, log, rows.Err()
}

// ErrBadTransition — недопустимый переход статуса.
type ErrBadTransition struct{ From, To domain.Status }

func (e ErrBadTransition) Error() string {
	return fmt.Sprintf("переход %s → %s не разрешён", e.From, e.To)
}

// UpdateRequest меняет статус и/или заметку. Строка блокируется (FOR UPDATE),
// чтобы два администратора не перезаписали изменения друг друга без записи в журнал.
func (s *Store) UpdateRequest(ctx context.Context, id, adminID int64, status *domain.Status, note *string) error {
	err := s.inTx(ctx, func(tx pgx.Tx) error {
		var cur domain.Status
		var curNote string
		err := tx.QueryRow(ctx, `SELECT status, admin_note FROM request WHERE id = $1 FOR UPDATE`, id).Scan(&cur, &curNote)
		if err != nil {
			return notFound(err)
		}
		newStatus, newNote := cur, curNote
		if status != nil && *status != cur {
			if !domain.CanTransition(cur, *status) {
				return ErrBadTransition{From: cur, To: *status}
			}
			newStatus = *status
		}
		if note != nil {
			newNote = *note
		}
		if newStatus == cur && newNote == curNote {
			return nil
		}
		if _, err := tx.Exec(ctx, `UPDATE request SET status = $2, admin_note = $3, updated_at = now() WHERE id = $1`,
			id, newStatus, newNote); err != nil {
			return err
		}
		if newStatus != cur {
			logNote := ""
			if note != nil {
				logNote = *note
			}
			_, err = tx.Exec(ctx, `
				INSERT INTO request_status_log (request_id, from_status, to_status, note, changed_by)
				VALUES ($1, $2, $3, $4, $5)`, id, cur, newStatus, logNote, adminID)
			return err
		}
		return nil
	})
	if err == nil {
		s.invalidateStats()
	}
	return err
}

// DeleteRequest безвозвратно удаляет заявку (отзыв согласия, FR-12) и пишет факт удаления
// в audit_log без персональных данных.
func (s *Store) DeleteRequest(ctx context.Context, id, adminID int64) error {
	err := s.inTx(ctx, func(tx pgx.Tx) error {
		var st domain.Status
		var created time.Time
		err := tx.QueryRow(ctx, `DELETE FROM request WHERE id = $1 RETURNING status, created_at`, id).Scan(&st, &created)
		if err != nil {
			return notFound(err)
		}
		details, _ := json.Marshal(map[string]any{"status": st, "createdAt": created})
		_, err = tx.Exec(ctx, `
			INSERT INTO audit_log (admin_id, action, entity, entity_id, details)
			VALUES ($1, 'request.delete', 'request', $2, $3)`, adminID, id, details)
		return err
	})
	if err == nil {
		s.invalidateStats()
	}
	return err
}

// Stats — данные для дашборда.
type Stats struct {
	Total     int            `json:"total"`
	ByStatus  map[string]int `json:"byStatus"`
	BySegment []SegmentCount `json:"bySegment"`
	ByDay     []DayCount     `json:"byDay"`
}

type SegmentCount struct {
	Code  *string `json:"code"`
	Title string  `json:"title"`
	Count int     `json:"count"`
}

type DayCount struct {
	Day   string `json:"day"`
	Count int    `json:"count"`
}

// statsQuery считает заявки по статусам, сценариям и по дням за последние days дней.
func (s *Store) statsQuery(ctx context.Context, days int) (Stats, error) {
	st := Stats{ByStatus: map[string]int{}, BySegment: []SegmentCount{}, ByDay: []DayCount{}}
	for _, v := range domain.AllStatuses {
		st.ByStatus[string(v)] = 0
	}
	// Один проход по таблице вместо двух: GROUPING SETS считает и по статусам, и по сценариям.
	// Строки с NULL в status — это итоги по сценарию, и наоборот (status в таблице NOT NULL).
	rows, err := s.pool.Query(ctx, `
		SELECT r.status::text, s.code, s.title, s.sort, count(*), GROUPING(r.status)
		FROM request r LEFT JOIN segment s ON s.id = r.segment_id
		GROUP BY GROUPING SETS ((r.status), (s.code, s.title, s.sort))`)
	if err != nil {
		return st, err
	}
	type segRow struct {
		c    SegmentCount
		sort *int16
	}
	var segs []segRow
	for rows.Next() {
		var status, code, title *string
		var sort *int16
		var n, bySegment int
		if err := rows.Scan(&status, &code, &title, &sort, &n, &bySegment); err != nil {
			rows.Close()
			return st, err
		}
		if bySegment == 0 { // строка итога по статусу
			st.ByStatus[*status] = n
			st.Total += n
			continue
		}
		t := "Не указан"
		if title != nil {
			t = *title
		}
		segs = append(segs, segRow{SegmentCount{Code: code, Title: t, Count: n}, sort})
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return st, err
	}
	// по убыванию числа заявок, при равенстве — в порядке справочника, «не указан» в конце
	sortSegments := func(i, j int) bool {
		if segs[i].c.Count != segs[j].c.Count {
			return segs[i].c.Count > segs[j].c.Count
		}
		if segs[i].sort == nil || segs[j].sort == nil {
			return segs[j].sort == nil && segs[i].sort != nil
		}
		return *segs[i].sort < *segs[j].sort
	}
	sort.Slice(segs, sortSegments)
	for _, r := range segs {
		st.BySegment = append(st.BySegment, r.c)
	}

	// Сначала заявки за период группируются по дню (индекс по created_at),
	// затем generate_series достраивает непрерывный ряд, включая дни без заявок.
	rows, err = s.pool.Query(ctx, `
		WITH per_day AS (
			SELECT created_at::date AS d, count(*) AS n
			FROM request
			WHERE created_at >= current_date - ($1::int - 1)
			GROUP BY 1
		)
		SELECT to_char(g, 'YYYY-MM-DD'), COALESCE(per_day.n, 0)
		FROM generate_series(current_date - ($1::int - 1), current_date, interval '1 day') AS g
		LEFT JOIN per_day ON per_day.d = g::date
		ORDER BY g`, days)
	if err != nil {
		return st, err
	}
	defer rows.Close()
	for rows.Next() {
		var c DayCount
		if err := rows.Scan(&c.Day, &c.Count); err != nil {
			return st, err
		}
		st.ByDay = append(st.ByDay, c)
	}
	return st, rows.Err()
}
