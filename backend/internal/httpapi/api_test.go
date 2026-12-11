package httpapi_test

// Интеграционные тесты API на реальной PostgreSQL.
// Запуск: TEST_DATABASE_URL=postgres://... go test ./...
// Номера T-xx совпадают с таблицей тестов в docs/testing.md.

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/cookiejar"
	"net/http/httptest"
	"net/url"
	"os"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"wexus/backend/internal/config"
	"wexus/backend/internal/domain"
	"wexus/backend/internal/httpapi"
	"wexus/backend/internal/service"
	"wexus/backend/internal/storage"
)

const (
	adminEmail = "admin@wexus.local"
	adminPass  = "test-password-123"
)

type fakeNotifier struct {
	mu  sync.Mutex
	ids []int64
}

func (f *fakeNotifier) NewRequest(_ context.Context, id int64, _ string) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.ids = append(f.ids, id)
	return nil
}

func (f *fakeNotifier) count() int {
	f.mu.Lock()
	defer f.mu.Unlock()
	return len(f.ids)
}

type env struct {
	t     *testing.T
	srv   *httptest.Server
	store *storage.Store
	note  *fakeNotifier
}

// setup поднимает API на чистой БД: все миграции откатываются и применяются заново.
func setup(t *testing.T) *env {
	t.Helper()
	url := os.Getenv("TEST_DATABASE_URL")
	if url == "" {
		t.Skip("TEST_DATABASE_URL не задан — интеграционные тесты пропущены")
	}
	ctx := context.Background()
	store, err := storage.Open(ctx, url)
	if err != nil {
		t.Fatal(err)
	}
	if err := store.MigrateDown(ctx); err != nil {
		t.Fatal(err)
	}
	if err := store.Migrate(ctx); err != nil {
		t.Fatal(err)
	}
	hash, _ := service.HashPassword(adminPass)
	if _, err := store.EnsureAdmin(ctx, adminEmail, hash); err != nil {
		t.Fatal(err)
	}
	cfg := config.Config{IPHashSalt: "test-salt-0123456789", SessionTTL: time.Hour, DedupWindow: 24 * time.Hour}
	log := slog.New(slog.NewTextHandler(io.Discard, nil))
	note := &fakeNotifier{}
	api := httpapi.New(httpapi.Deps{
		Config: cfg, Log: log, Store: store,
		Requests: &service.Requests{Store: store, Notifier: note, Log: log, IPHashSalt: cfg.IPHashSalt,
			DedupWindow: cfg.DedupWindow, Now: time.Now},
		Auth: &service.Auth{Store: store, SessionTTL: cfg.SessionTTL, Now: time.Now},
	})
	srv := httptest.NewServer(api.Handler())
	t.Cleanup(func() { srv.Close(); store.Close() })
	return &env{t: t, srv: srv, store: store, note: note}
}

type client struct {
	e    *env
	http *http.Client
	csrf string
}

func (e *env) client() *client {
	jar, _ := cookiejar.New(nil)
	return &client{e: e, http: &http.Client{Jar: jar}}
}

type resp struct {
	Code   int
	Header http.Header
	Body   []byte
}

func (r resp) json(t *testing.T) map[string]any {
	t.Helper()
	var m map[string]any
	if err := json.Unmarshal(r.Body, &m); err != nil {
		t.Fatalf("ответ не JSON: %s", r.Body)
	}
	return m
}

func (c *client) do(method, path string, body any) resp {
	c.e.t.Helper()
	var rd io.Reader
	if body != nil {
		b, _ := json.Marshal(body)
		rd = bytes.NewReader(b)
	}
	req, _ := http.NewRequest(method, c.e.srv.URL+path, rd)
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	if c.csrf != "" {
		req.Header.Set("X-CSRF-Token", c.csrf)
	}
	res, err := c.http.Do(req)
	if err != nil {
		c.e.t.Fatal(err)
	}
	defer res.Body.Close()
	b, _ := io.ReadAll(res.Body)
	return resp{Code: res.StatusCode, Header: res.Header, Body: b}
}

func (c *client) login() {
	c.e.t.Helper()
	r := c.do("POST", "/api/auth/login", map[string]string{"email": adminEmail, "password": adminPass})
	if r.Code != 200 {
		c.e.t.Fatalf("вход: %d %s", r.Code, r.Body)
	}
	c.csrf = r.json(c.e.t)["csrfToken"].(string)
}

func validForm(email string) map[string]any {
	return map[string]any{
		"name": "Анна Петрова", "email": email, "segment": "media",
		"comment": "Хочу проверить просмотр отснятого без сети", "consent": true, "consentVersion": "2026-11-v2",
	}
}

func validInput(email string) domain.CreateRequestInput {
	return domain.CreateRequestInput{Name: "Анна Петрова", Email: email, Segment: "media",
		Comment: "Хочу проверить просмотр отснятого без сети", Consent: true, ConsentVersion: "2026-11-v2"}
}

func (e *env) countRequests() int {
	e.t.Helper()
	st, err := e.store.Stats(context.Background(), 1)
	if err != nil {
		e.t.Fatal(err)
	}
	return st.Total
}

func expect(t *testing.T, r resp, code int) {
	t.Helper()
	if r.Code != code {
		t.Fatalf("ожидался код %d, получен %d: %s", code, r.Code, r.Body)
	}
}

// T-01 (FR-01): валидная заявка сохраняется со статусом new, гость получает подтверждение.
func TestT01_CreateRequest(t *testing.T) {
	e := setup(t)
	r := e.client().do("POST", "/api/requests", validForm("anna@example.ru"))
	expect(t, r, 201)
	body := r.json(t)
	if body["status"] != "created" || body["id"] == nil {
		t.Fatalf("тело ответа: %v", body)
	}
	id := int64(body["id"].(float64))
	req, log, err := e.store.GetRequest(context.Background(), id)
	if err != nil {
		t.Fatal(err)
	}
	if req.Status != "new" || req.Email != "anna@example.ru" || *req.Segment != "media" || len(log) != 1 {
		t.Fatalf("запись в БД: %+v, журнал: %d", req, len(log))
	}
	// FR-11: уведомление вызвано (в фоне)
	deadline := time.Now().Add(2 * time.Second)
	for e.note.count() == 0 && time.Now().Before(deadline) {
		time.Sleep(20 * time.Millisecond)
	}
	if e.note.count() != 1 {
		t.Fatal("уведомление о новой заявке не отправлено")
	}
}

// T-02 (FR-02): без согласия — 422, запись не создаётся.
func TestT02_NoConsent(t *testing.T) {
	e := setup(t)
	f := validForm("anna@example.ru")
	f["consent"] = false
	r := e.client().do("POST", "/api/requests", f)
	expect(t, r, 422)
	if fields := r.json(t)["fields"].(map[string]any); fields["consent"] == nil {
		t.Fatalf("нет ошибки по полю consent: %s", r.Body)
	}
	if n := e.countRequests(); n != 0 {
		t.Fatalf("создано %d заявок", n)
	}
}

// T-03 (FR-02): некорректный e-mail и пустое имя — 422 с ошибками по полям.
func TestT03_InvalidEmail(t *testing.T) {
	e := setup(t)
	f := validForm("abc@")
	f["name"] = "  "
	r := e.client().do("POST", "/api/requests", f)
	expect(t, r, 422)
	fields := r.json(t)["fields"].(map[string]any)
	if fields["email"] == nil || fields["name"] == nil {
		t.Fatalf("ожидались ошибки email и name: %s", r.Body)
	}
	// неизвестное поле в JSON отклоняется целиком
	f = validForm("ok@example.ru")
	f["isAdmin"] = true
	expect(t, e.client().do("POST", "/api/requests", f), 400)
	if n := e.countRequests(); n != 0 {
		t.Fatalf("создано %d заявок", n)
	}
}

// T-04 (FR-03): повтор с того же e-mail (в другом регистре) за 24 ч не создаёт дубль.
func TestT04_Duplicate(t *testing.T) {
	e := setup(t)
	c := e.client()
	expect(t, c.do("POST", "/api/requests", validForm("anna@example.ru")), 201)
	r := c.do("POST", "/api/requests", validForm("ANNA@Example.ru"))
	expect(t, r, 200)
	if r.json(t)["status"] != "duplicate" {
		t.Fatalf("ожидался статус duplicate: %s", r.Body)
	}
	if n := e.countRequests(); n != 1 {
		t.Fatalf("в БД %d заявок, ожидалась 1", n)
	}
}

// T-26 (FR-03): одновременная отправка нескольких заявок с одним e-mail.
// Через HTTP — 5 параллельных запросов (больше не пропустит лимит частоты с одного IP),
// напрямую через сервис — 30 параллельных вызовов с другим e-mail. На каждый адрес
// в БД должна остаться одна запись, уведомление — по одному на адрес.
func TestT26_ConcurrentDuplicates(t *testing.T) {
	e := setup(t)
	const httpN = 5
	codes := make([]int, httpN)
	var wg sync.WaitGroup
	start := make(chan struct{})
	for i := 0; i < httpN; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			<-start
			b, _ := json.Marshal(validForm("race@example.ru"))
			res, err := http.Post(e.srv.URL+"/api/requests", "application/json", bytes.NewReader(b))
			if err != nil {
				t.Error(err)
				return
			}
			res.Body.Close()
			codes[i] = res.StatusCode
		}(i)
	}
	close(start)
	wg.Wait()
	created := 0
	for _, c := range codes {
		switch c {
		case 201:
			created++
		case 200:
		default:
			t.Fatalf("неожиданный код ответа %d", c)
		}
	}
	if created != 1 {
		t.Fatalf("создано %d заявок из %d параллельных запросов, ожидалась 1 (коды %v)", created, httpN, codes)
	}

	log := slog.New(slog.NewTextHandler(io.Discard, nil))
	svc := &service.Requests{Store: e.store, Notifier: e.note, Log: log, IPHashSalt: "test-salt-0123456789",
		DedupWindow: 24 * time.Hour, Now: time.Now}
	const svcN = 30
	outcomes := make([]service.CreateOutcome, svcN)
	start2 := make(chan struct{})
	for i := 0; i < svcN; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			<-start2
			in := validInput("Race2@Example.ru")
			o, _, fe, err := svc.Create(context.Background(), in, service.Meta{IP: "10.0.0." + strconv.Itoa(i)})
			if err != nil || len(fe) > 0 {
				t.Errorf("ошибка сервиса: %v %v", err, fe)
			}
			outcomes[i] = o
		}(i)
	}
	close(start2)
	wg.Wait()
	createdSvc := 0
	for _, o := range outcomes {
		if o == service.Created {
			createdSvc++
		}
	}
	if createdSvc != 1 {
		t.Fatalf("из %d одновременных вызовов создано %d заявок, ожидалась 1", svcN, createdSvc)
	}
	if n := e.countRequests(); n != 2 {
		t.Fatalf("в БД %d заявок, ожидалось 2 (по одной на адрес)", n)
	}
	time.Sleep(200 * time.Millisecond) // уведомление уходит в фоновой горутине
	if n := e.note.count(); n != 2 {
		t.Fatalf("уведомлений %d, ожидалось 2", n)
	}
}

// T-11 (FR-03): заполненное поле-ловушка — ответ как у успеха, но запись не создаётся.
func TestT11_Honeypot(t *testing.T) {
	e := setup(t)
	f := validForm("bot@example.ru")
	f["website"] = "http://spam.example"
	expect(t, e.client().do("POST", "/api/requests", f), 201)
	if n := e.countRequests(); n != 0 {
		t.Fatalf("ловушка не сработала, в БД %d заявок", n)
	}
}

// T-12 (FR-03): больше 5 отправок в минуту с одного IP — 429 и заголовок Retry-After.
func TestT12_RateLimit(t *testing.T) {
	e := setup(t)
	c := e.client()
	for i := 0; i < 5; i++ {
		f := validForm("user" + string(rune('a'+i)) + "@example.ru")
		expect(t, c.do("POST", "/api/requests", f), 201)
	}
	r := c.do("POST", "/api/requests", validForm("user-z@example.ru"))
	expect(t, r, 429)
	if r.Header.Get("Retry-After") == "" {
		t.Fatal("нет заголовка Retry-After")
	}
}

// T-07 (FR-06): защищённые маршруты без сессии — 401.
func TestT07_AdminRequiresSession(t *testing.T) {
	e := setup(t)
	c := e.client()
	for _, p := range []string{"/api/admin/requests", "/api/admin/stats", "/api/admin/requests.csv", "/api/auth/me"} {
		expect(t, c.do("GET", p, nil), 401)
	}
	expect(t, c.do("PATCH", "/api/admin/requests/1", map[string]string{"status": "contacted"}), 401)
}

// T-13 (FR-06): неверный пароль — 401; верный — сессия и CSRF-токен; после выхода — снова 401.
func TestT13_LoginLogout(t *testing.T) {
	e := setup(t)
	c := e.client()
	expect(t, c.do("POST", "/api/auth/login", map[string]string{"email": adminEmail, "password": "wrong-password"}), 401)
	expect(t, c.do("POST", "/api/auth/login", map[string]string{"email": "nobody@x.ru", "password": adminPass}), 401)
	c.login()
	me := c.do("GET", "/api/auth/me", nil)
	expect(t, me, 200)
	if me.json(t)["email"] != adminEmail {
		t.Fatalf("me: %s", me.Body)
	}
	expect(t, c.do("POST", "/api/auth/logout", nil), 204)
	expect(t, c.do("GET", "/api/auth/me", nil), 401)
}

func seed(t *testing.T, e *env, n int) []int64 {
	t.Helper()
	ids := []int64{}
	segs := []string{"media", "team", "study"}
	for i := 0; i < n; i++ {
		id, err := e.store.CreateRequest(context.Background(), storage.NewRequest{
			Name: "Тестер " + string(rune('А'+i)), Email: "tester" + string(rune('a'+i)) + "@example.ru",
			Segment: segs[i%3], ConsentVersion: "2026-11-v2", ConsentAt: time.Now(), IPHash: strings.Repeat("0", 64),
		})
		if err != nil {
			t.Fatal(err)
		}
		ids = append(ids, id)
	}
	return ids
}

// T-14 (FR-07): фильтр по статусу, поиск, сортировка, пагинация; неверный статус — 422.
func TestT14_ListFilters(t *testing.T) {
	e := setup(t)
	ids := seed(t, e, 5)
	c := e.client()
	c.login()
	expect(t, c.do("PATCH", "/api/admin/requests/"+itoa(ids[0]), map[string]string{"status": "contacted"}), 200)

	r := c.do("GET", "/api/admin/requests?status=contacted", nil)
	expect(t, r, 200)
	b := r.json(t)
	if b["total"].(float64) != 1 {
		t.Fatalf("фильтр по статусу: %s", r.Body)
	}
	r = c.do("GET", "/api/admin/requests?q=TESTERB", nil)
	if r.json(t)["total"].(float64) != 1 {
		t.Fatalf("поиск без учёта регистра: %s", r.Body)
	}
	r = c.do("GET", "/api/admin/requests?segment=media", nil)
	if r.json(t)["total"].(float64) != 2 {
		t.Fatalf("фильтр по сценарию: %s", r.Body)
	}
	r = c.do("GET", "/api/admin/requests?per_page=2&page=3&sort=created_at", nil)
	b = r.json(t)
	if b["total"].(float64) != 5 || len(b["items"].([]any)) != 1 {
		t.Fatalf("пагинация: %s", r.Body)
	}
	expect(t, c.do("GET", "/api/admin/requests?status=foo", nil), 422)
	expect(t, c.do("GET", "/api/admin/requests?page=0", nil), 422)
}

// T-08 (FR-08): статус вне справочника — 422; допустимый — сохраняется и пишется в журнал.
func TestT08_UpdateStatus(t *testing.T) {
	e := setup(t)
	id := seed(t, e, 1)[0]
	c := e.client()
	c.login()
	path := "/api/admin/requests/" + itoa(id)
	expect(t, c.do("PATCH", path, map[string]string{"status": "foo"}), 422)

	r := c.do("PATCH", path, map[string]string{"status": "contacted", "note": "Написали на почту"})
	expect(t, r, 200)
	b := r.json(t)
	req := b["request"].(map[string]any)
	log := b["log"].([]any)
	if req["status"] != "contacted" || req["adminNote"] != "Написали на почту" || len(log) != 2 {
		t.Fatalf("после смены статуса: %s", r.Body)
	}
	last := log[1].(map[string]any)
	if last["fromStatus"] != "new" || last["toStatus"] != "contacted" || last["changedBy"] != adminEmail {
		t.Fatalf("запись журнала: %v", last)
	}
	// только заметка — журнал статусов не растёт
	r = c.do("PATCH", path, map[string]string{"note": "Ждём ответа"})
	if len(r.json(t)["log"].([]any)) != 2 {
		t.Fatal("изменение заметки не должно добавлять запись журнала статусов")
	}
	expect(t, c.do("PATCH", "/api/admin/requests/99999", map[string]string{"status": "contacted"}), 404)
}

// T-15 (FR-08): недопустимый переход (связались → новая) — 409.
func TestT15_BadTransition(t *testing.T) {
	e := setup(t)
	id := seed(t, e, 1)[0]
	c := e.client()
	c.login()
	path := "/api/admin/requests/" + itoa(id)
	expect(t, c.do("PATCH", path, map[string]string{"status": "invited"}), 409)
	expect(t, c.do("PATCH", path, map[string]string{"status": "contacted"}), 200)
	expect(t, c.do("PATCH", path, map[string]string{"status": "new"}), 409)
}

// T-16 (NFR-02): изменение без CSRF-токена — 403, даже при действующей сессии.
func TestT16_CSRF(t *testing.T) {
	e := setup(t)
	id := seed(t, e, 1)[0]
	c := e.client()
	c.login()
	c.csrf = "forged"
	expect(t, c.do("PATCH", "/api/admin/requests/"+itoa(id), map[string]string{"status": "contacted"}), 403)
	c.csrf = ""
	expect(t, c.do("DELETE", "/api/admin/requests/"+itoa(id), nil), 403)
}

// T-09: попытка SQL-инъекции в поиске — без ошибки, без утечки, таблица цела.
func TestT09_SQLInjection(t *testing.T) {
	e := setup(t)
	seed(t, e, 3)
	c := e.client()
	c.login()
	for _, q := range []string{"' OR '1'='1", "'; DROP TABLE request; --", "%", "_"} {
		r := c.do("GET", "/api/admin/requests?q="+urlQuery(q), nil)
		expect(t, r, 200)
		if r.json(t)["total"].(float64) != 0 {
			t.Fatalf("запрос %q вернул записи: %s", q, r.Body)
		}
	}
	if n := e.countRequests(); n != 3 {
		t.Fatalf("после попыток инъекции в БД %d заявок", n)
	}
}

// T-17 (FR-09): статистика совпадает с данными в БД.
func TestT17_Stats(t *testing.T) {
	e := setup(t)
	ids := seed(t, e, 4)
	c := e.client()
	c.login()
	c.do("PATCH", "/api/admin/requests/"+itoa(ids[0]), map[string]string{"status": "rejected"})
	r := c.do("GET", "/api/admin/stats?days=7", nil)
	expect(t, r, 200)
	b := r.json(t)
	bs := b["byStatus"].(map[string]any)
	days := b["byDay"].([]any)
	if b["total"].(float64) != 4 || bs["new"].(float64) != 3 || bs["rejected"].(float64) != 1 || len(days) != 7 {
		t.Fatalf("статистика: %s", r.Body)
	}
	if days[6].(map[string]any)["count"].(float64) != 4 {
		t.Fatalf("за сегодня должно быть 4 заявки: %v", days[6])
	}
}

// T-18 (FR-10): CSV в UTF-8 с BOM, разделитель «;», защита от CSV-инъекции.
func TestT18_CSV(t *testing.T) {
	e := setup(t)
	_, err := e.store.CreateRequest(context.Background(), storage.NewRequest{
		Name: "=HYPERLINK(\"http://evil\")", Email: "csv@example.ru", ConsentVersion: "2026-11-v2",
		ConsentAt: time.Now(), IPHash: strings.Repeat("0", 64),
	})
	if err != nil {
		t.Fatal(err)
	}
	c := e.client()
	c.login()
	r := c.do("GET", "/api/admin/requests.csv", nil)
	expect(t, r, 200)
	if !bytes.HasPrefix(r.Body, []byte{0xEF, 0xBB, 0xBF}) {
		t.Fatal("нет BOM")
	}
	lines := strings.Split(strings.TrimSpace(string(r.Body[3:])), "\n")
	if len(lines) != 2 || !strings.HasPrefix(lines[0], "№;Дата;Имя") {
		t.Fatalf("CSV: %q", lines)
	}
	if !strings.Contains(lines[1], `'=HYPERLINK`) {
		t.Fatalf("формула не экранирована: %s", lines[1])
	}
}

// T-19 (FR-12): удаление заявки необратимо и фиксируется в журнале без персональных данных.
func TestT19_Delete(t *testing.T) {
	e := setup(t)
	id := seed(t, e, 1)[0]
	c := e.client()
	c.login()
	path := "/api/admin/requests/" + itoa(id)
	expect(t, c.do("DELETE", path, nil), 204)
	expect(t, c.do("GET", path, nil), 404)
	expect(t, c.do("DELETE", path, nil), 404)
	var action, details string
	err := e.storeQueryRow(`SELECT action, details::text FROM audit_log WHERE entity_id = $1`, id, &action, &details)
	if err != nil || action != "request.delete" || strings.Contains(details, "@") {
		t.Fatalf("audit_log: %v %q %q", err, action, details)
	}
}

// T-20 (FR-05): изменения настроек сразу видны в публичной конфигурации; неверные — 422.
func TestT20_Settings(t *testing.T) {
	e := setup(t)
	c := e.client()
	pub := c.do("GET", "/api/public/config", nil)
	expect(t, pub, 200)
	if pub.json(t)["calc"].(map[string]any)["defaultFee"].(float64) != 299 {
		t.Fatalf("исходная плата: %s", pub.Body)
	}
	c.login()
	st := c.do("GET", "/api/admin/settings", nil).json(t)
	st["calc"].(map[string]any)["defaultFee"] = 399
	expect(t, c.do("PUT", "/api/admin/settings", st), 200)
	pub = c.do("GET", "/api/public/config", nil)
	if pub.json(t)["calc"].(map[string]any)["defaultFee"].(float64) != 399 {
		t.Fatalf("новая плата не применилась: %s", pub.Body)
	}
	// накопители из сида: четыре типа, первый — флешка; подпись меняется без пересборки
	kinds := st["storageKinds"].([]any)
	if len(kinds) != 4 || kinds[0].(map[string]any)["code"] != "flash" {
		t.Fatalf("справочник накопителей: %v", kinds)
	}
	kinds[0].(map[string]any)["label"] = "USB-флешка"
	expect(t, c.do("PUT", "/api/admin/settings", st), 200)
	pub = c.do("GET", "/api/public/config", nil)
	if pub.json(t)["storageKinds"].([]any)[0].(map[string]any)["label"] != "USB-флешка" {
		t.Fatalf("новая подпись накопителя не применилась: %s", pub.Body)
	}
	kinds[1].(map[string]any)["code"] = "floppy" // неизвестный тип
	r := c.do("PUT", "/api/admin/settings", st)
	expect(t, r, 422)
	if r.json(t)["fields"].(map[string]any)["storageKinds"] == nil {
		t.Fatalf("нет ошибки storageKinds: %s", r.Body)
	}
	kinds[1].(map[string]any)["code"] = "ssd"
	st["calc"].(map[string]any)["defaultTerm"] = 4 // нет в списке сроков
	r = c.do("PUT", "/api/admin/settings", st)
	expect(t, r, 422)
	if r.json(t)["fields"].(map[string]any)["defaultTerm"] == nil {
		t.Fatalf("нет ошибки defaultTerm: %s", r.Body)
	}
}

func itoa(n int64) string { return strconv.FormatInt(n, 10) }

func urlQuery(s string) string { return url.QueryEscape(s) }

func (e *env) storeQueryRow(q string, arg any, dst ...any) error {
	return e.store.QueryRow(context.Background(), q, arg).Scan(dst...)
}
