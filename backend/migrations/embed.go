// Package migrations встраивает SQL-миграции в бинарник API,
// чтобы схема БД применялась при запуске без отдельного инструмента.
package migrations

import "embed"

//go:embed *.sql
var FS embed.FS
