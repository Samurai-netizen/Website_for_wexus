-- +goose Up
-- Смена концепции устройства (ноябрь 2026): внутри WEXUS больше нет собственного накопителя.
-- Пользователь подключает свои носители — флешку, внешний SSD или HDD, смартфон — к одному
-- из двух портов USB Type-C, и устройство раздаёт их по Wi-Fi. Линейка объёмов
-- (256 GB … 2 TB) теряет смысл и заменяется справочником поддерживаемых накопителей.
DROP TABLE product_variant;

-- Код определяет рисунок на чертеже сайта, поэтому допускаются только известные значения;
-- подписи и пояснения администратор меняет в разделе «Настройки» без пересборки (FR-05).
CREATE TABLE storage_kind (
    id         SMALLSERIAL  PRIMARY KEY,
    code       VARCHAR(16)  NOT NULL UNIQUE CHECK (code IN ('flash', 'ssd', 'hdd', 'phone')),
    label      VARCHAR(24)  NOT NULL,
    connection VARCHAR(160) NOT NULL DEFAULT '',
    note       VARCHAR(200) NOT NULL DEFAULT '',
    sort       SMALLINT     NOT NULL DEFAULT 0
);

INSERT INTO storage_kind (code, label, connection, note, sort) VALUES
    ('flash', 'Флешка',  'USB-C напрямую, USB-A — через переходник',
                         'Потребляет меньше всего энергии, поэтому с ней устройство дольше работает от батареи.', 10),
    ('ssd',   'SSD',     'Внешний SSD по кабелю USB',
                         'Быстрый и бесшумный: подходит для фото и видео, которые нужно смотреть сразу.', 20),
    ('hdd',   'HDD',     'Внешний 2,5″ диск по кабелю USB',
                         'Самый большой объём за свои деньги. Потребляет больше флешки, поэтому батарея садится быстрее.', 30),
    ('phone', 'Телефон', 'Кабелем USB-C в режиме передачи файлов',
                         'Фото и документы с телефона становятся доступны всем, кто подключён к WEXUS.', 40);

-- Характеристики рабочего прототипа rev 02. Строка «Модель, ревизия» теперь обычная
-- строка таблицы: она больше не зависит от выбранного объёма.
DELETE FROM device_spec;
INSERT INTO device_spec (label, value, preliminary, sort) VALUES
    ('Модель, ревизия',            'WX–01 prototype / rev 02', false, 10),
    ('Плата',                      'Radxa ZERO 3W, RK3566', false, 20),
    ('Беспроводная связь',         'Wi-Fi 6: своя сеть или роутер', false, 30),
    ('Порты для накопителей',      '2 × USB Type-C', false, 40),
    ('Что подключается',           'Флешки, SSD, HDD, смартфоны', false, 50),
    ('Аккумулятор',                'Li-Po 3,7 В, 1500 мА·ч', false, 60),
    ('Потребление при 5 В',        'ожидание 0,5–1 Вт, работа 1–2 Вт', false, 70),
    ('Подключений сразу',          'до 4 устройств', true, 80),
    ('Скорость передачи',          'зависит от накопителя, уточняется', true, 90),
    ('Шифрование',                 'уточняется', true, 100);

-- +goose Down
DROP TABLE storage_kind;

CREATE TABLE product_variant (
    id           SMALLSERIAL PRIMARY KEY,
    capacity_gb  INTEGER      NOT NULL UNIQUE CHECK (capacity_gb > 0),
    label        VARCHAR(16)  NOT NULL,
    release_note VARCHAR(120) NOT NULL DEFAULT '',
    is_available BOOLEAN      NOT NULL DEFAULT true,
    sort         SMALLINT     NOT NULL DEFAULT 0
);
INSERT INTO product_variant (capacity_gb, label, release_note, is_available, sort) VALUES
    (256,  '256 GB', 'ожидается к концу 2027', false, 10),
    (512,  '512 GB', 'ожидается к концу 2027', false, 20),
    (1024, '1 TB',   'выйдет весной 2027',     true,  30),
    (2048, '2 TB',   'ожидается к концу 2027', false, 40);

DELETE FROM device_spec;
INSERT INTO device_spec (label, value, preliminary, sort) VALUES
    ('Габариты',                   '96 × 72 × 9 мм', false, 10),
    ('Интерфейс',                  'USB Type-C', false, 20),
    ('Одновременных подключений',  '4', true, 30),
    ('Время автономной работы',    'До 5 дней в режиме ожидания, до 10 часов активной работы', true, 40),
    ('Скорость передачи',          'До 400 Мб/с', true, 50),
    ('Шифрование',                 'Финальная технология шифрования данных уточняется', true, 60);
