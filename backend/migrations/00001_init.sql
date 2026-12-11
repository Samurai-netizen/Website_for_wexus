-- +goose Up
-- Исходная схема веб-платформы WEXUS: заявки на тестирование прототипа,
-- администраторы и сессии, справочники и настройки публичного сайта.

CREATE TYPE request_status AS ENUM ('new', 'contacted', 'invited', 'rejected', 'archived');

CREATE TABLE admin_user (
    id            BIGSERIAL PRIMARY KEY,
    email         VARCHAR(120) NOT NULL,
    password_hash TEXT         NOT NULL,
    created_at    TIMESTAMPTZ  NOT NULL DEFAULT now()
);
CREATE UNIQUE INDEX admin_user_email_uq ON admin_user (lower(email));

CREATE TABLE session (
    id         BIGSERIAL PRIMARY KEY,
    user_id    BIGINT      NOT NULL REFERENCES admin_user (id) ON DELETE CASCADE,
    token_hash BYTEA       NOT NULL UNIQUE,  -- SHA-256 от токена; сам токен хранится только в cookie
    csrf_token TEXT        NOT NULL,
    expires_at TIMESTAMPTZ NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE INDEX session_expires_idx ON session (expires_at);

-- Справочник сценариев использования («Как планируешь использовать?»)
CREATE TABLE segment (
    id    SMALLSERIAL PRIMARY KEY,
    code  VARCHAR(32)  NOT NULL UNIQUE,
    title VARCHAR(120) NOT NULL,
    sort  SMALLINT     NOT NULL DEFAULT 0
);

CREATE TABLE request (
    id                   BIGSERIAL PRIMARY KEY,
    name                 VARCHAR(80)    NOT NULL CHECK (length(btrim(name)) > 0),
    email                VARCHAR(120)   NOT NULL CHECK (position('@' IN email) > 1),
    segment_id           SMALLINT       REFERENCES segment (id) ON DELETE SET NULL,
    comment              VARCHAR(1000)  NOT NULL DEFAULT '',
    consent_at           TIMESTAMPTZ    NOT NULL,
    consent_text_version VARCHAR(32)    NOT NULL,
    status               request_status NOT NULL DEFAULT 'new',
    admin_note           VARCHAR(2000)  NOT NULL DEFAULT '',
    ip_hash              CHAR(64)       NOT NULL,  -- SHA-256(соль + IP), сам IP не хранится
    user_agent           VARCHAR(300)   NOT NULL DEFAULT '',
    utm_source           VARCHAR(100),
    created_at           TIMESTAMPTZ    NOT NULL DEFAULT now(),
    updated_at           TIMESTAMPTZ    NOT NULL DEFAULT now()
);
CREATE INDEX request_status_created_idx ON request (status, created_at DESC);
CREATE INDEX request_email_created_idx ON request (lower(email), created_at DESC);

CREATE TABLE request_status_log (
    id          BIGSERIAL PRIMARY KEY,
    request_id  BIGINT         NOT NULL REFERENCES request (id) ON DELETE CASCADE,
    from_status request_status,
    to_status   request_status NOT NULL,
    note        VARCHAR(2000)  NOT NULL DEFAULT '',
    changed_by  BIGINT         REFERENCES admin_user (id) ON DELETE SET NULL,
    changed_at  TIMESTAMPTZ    NOT NULL DEFAULT now()
);
CREATE INDEX request_status_log_request_idx ON request_status_log (request_id, changed_at);

-- Журнал действий администратора, который переживает удаление заявки (FR-12).
-- Персональные данные удалённой заявки сюда не пишутся.
CREATE TABLE audit_log (
    id         BIGSERIAL PRIMARY KEY,
    admin_id   BIGINT      REFERENCES admin_user (id) ON DELETE SET NULL,
    action     VARCHAR(64) NOT NULL,
    entity     VARCHAR(64) NOT NULL,
    entity_id  BIGINT,
    details    JSONB       NOT NULL DEFAULT '{}'::jsonb,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE product_variant (
    id           SMALLSERIAL PRIMARY KEY,
    capacity_gb  INTEGER      NOT NULL UNIQUE CHECK (capacity_gb > 0),
    label        VARCHAR(16)  NOT NULL,
    release_note VARCHAR(120) NOT NULL DEFAULT '',
    is_available BOOLEAN      NOT NULL DEFAULT true,
    sort         SMALLINT     NOT NULL DEFAULT 0
);

CREATE TABLE device_spec (
    id    SMALLSERIAL PRIMARY KEY,
    label VARCHAR(80)  NOT NULL,
    value VARCHAR(200) NOT NULL,
    preliminary BOOLEAN NOT NULL DEFAULT false,  -- значение предварительное, показывается приглушённо
    sort  SMALLINT     NOT NULL DEFAULT 0
);

-- Параметры калькулятора окупаемости. Одна строка (id = 1).
CREATE TABLE calc_settings (
    id             SMALLINT    PRIMARY KEY DEFAULT 1 CHECK (id = 1),
    default_fee    INTEGER     NOT NULL CHECK (default_fee >= 0),
    fee_step       INTEGER     NOT NULL CHECK (fee_step > 0),
    default_price  INTEGER     NOT NULL CHECK (default_price > 0),
    price_step     INTEGER     NOT NULL CHECK (price_step > 0),
    terms          SMALLINT[]  NOT NULL,
    default_term   SMALLINT    NOT NULL,
    max_term_years SMALLINT    NOT NULL CHECK (max_term_years BETWEEN 1 AND 30),
    updated_at     TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_by     BIGINT      REFERENCES admin_user (id) ON DELETE SET NULL,
    CHECK (default_term = ANY (terms)),
    CHECK (default_term <= max_term_years)
);

-- +goose Down
DROP TABLE calc_settings;
DROP TABLE device_spec;
DROP TABLE product_variant;
DROP TABLE audit_log;
DROP TABLE request_status_log;
DROP TABLE request;
DROP TABLE segment;
DROP TABLE session;
DROP TABLE admin_user;
DROP TYPE request_status;
