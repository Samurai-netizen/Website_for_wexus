-- +goose Up
-- Оптимизация по результатам нагрузочного теста (NFR-01).
-- Поиск в админ-панели идёт по подстроке (ILIKE '%…%'): обычный B-tree индекс здесь
-- не работает, а триграммный GIN-индекс (pg_trgm) позволяет не просматривать всю таблицу.
CREATE EXTENSION IF NOT EXISTS pg_trgm;
CREATE INDEX request_name_trgm_idx  ON request USING gin (name gin_trgm_ops);
CREATE INDEX request_email_trgm_idx ON request USING gin (email gin_trgm_ops);
-- Статистика по дням выбирает заявки за период по дате создания.
CREATE INDEX request_created_idx ON request (created_at);
-- Внешний ключ на справочник сценариев: ускоряет группировку и удаление сценария.
CREATE INDEX request_segment_idx ON request (segment_id);

-- +goose Down
DROP INDEX request_segment_idx;
DROP INDEX request_created_idx;
DROP INDEX request_email_trgm_idx;
DROP INDEX request_name_trgm_idx;
