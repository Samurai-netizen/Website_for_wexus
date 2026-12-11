-- +goose Up
-- Справочники и начальные значения публичного сайта.
-- Значения взяты из прототипа лендинга WEXUS и являются допущениями,
-- а не окончательными характеристиками устройства.

INSERT INTO segment (code, title, sort) VALUES
    ('personal',  'Безопасное хранение личных данных', 10),
    ('corporate', 'Безопасное хранение корпоративных данных', 20),
    ('study',     'Учёба, тяжёлые файлы', 30),
    ('media',     'Фото и видеосъёмка', 40),
    ('team',      'Общий доступ в небольшой команде', 50),
    ('travel',    'Поездки без стабильной сети', 60),
    ('other',     'Другое', 70);

-- is_available = true — ревизия прототипа уже существует (rev 01), остальные «в плане».
INSERT INTO product_variant (capacity_gb, label, release_note, is_available, sort) VALUES
    (256,  '256 GB', 'ожидается к концу 2027', false, 10),
    (512,  '512 GB', 'ожидается к концу 2027', false, 20),
    (1024, '1 TB',   'выйдет весной 2027',     true,  30),
    (2048, '2 TB',   'ожидается к концу 2027', false, 40);

-- Строка «Модель, ревизия» строится на сайте из выбранного объёма и сюда не входит.
INSERT INTO device_spec (label, value, preliminary, sort) VALUES
    ('Габариты',                   '96 × 72 × 9 мм', false, 10),
    ('Интерфейс',                  'USB Type-C', false, 20),
    ('Одновременных подключений',  '4', true, 30),
    ('Время автономной работы',    'До 5 дней в режиме ожидания, до 10 часов активной работы', true, 40),
    ('Скорость передачи',          'До 400 Мб/с', true, 50),
    ('Шифрование',                 'Финальная технология шифрования данных уточняется', true, 60);

INSERT INTO calc_settings (id, default_fee, fee_step, default_price, price_step, terms, default_term, max_term_years)
VALUES (1, 299, 10, 7990, 500, '{1,2,3,5,7,10}', 5, 10);

-- +goose Down
DELETE FROM calc_settings;
DELETE FROM device_spec;
DELETE FROM product_variant;
DELETE FROM segment;
