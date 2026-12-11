package storage

import (
	"context"

	"github.com/jackc/pgx/v5"

	"wexus/backend/internal/domain"
)

// PublicConfig собирает настройки сайта из справочников и calc_settings.
func (s *Store) PublicConfig(ctx context.Context) (domain.PublicConfig, error) {
	cfg := domain.PublicConfig{ConsentVersion: domain.ConsentVersion}
	var terms []int16
	err := s.pool.QueryRow(ctx, `
		SELECT default_fee, fee_step, default_price, price_step, terms, default_term, max_term_years
		FROM calc_settings WHERE id = 1`).Scan(
		&cfg.Calc.DefaultFee, &cfg.Calc.FeeStep, &cfg.Calc.DefaultPrice, &cfg.Calc.PriceStep,
		&terms, &cfg.Calc.DefaultTerm, &cfg.Calc.MaxTermYears)
	if err != nil {
		return cfg, err
	}
	for _, t := range terms {
		cfg.Calc.Terms = append(cfg.Calc.Terms, int(t))
	}

	if cfg.StorageKinds, err = collect(ctx, s, `SELECT code, label, connection, note
		FROM storage_kind ORDER BY sort, id`, func(r pgx.Rows) (domain.StorageKind, error) {
		var v domain.StorageKind
		return v, r.Scan(&v.Code, &v.Label, &v.Connection, &v.Note)
	}); err != nil {
		return cfg, err
	}
	if cfg.Specs, err = collect(ctx, s, `SELECT label, value, preliminary FROM device_spec ORDER BY sort, id`,
		func(r pgx.Rows) (domain.Spec, error) {
			var v domain.Spec
			return v, r.Scan(&v.Label, &v.Value, &v.Preliminary)
		}); err != nil {
		return cfg, err
	}
	cfg.Segments, err = collect(ctx, s, `SELECT code, title FROM segment ORDER BY sort, id`,
		func(r pgx.Rows) (domain.Segment, error) {
			var v domain.Segment
			return v, r.Scan(&v.Code, &v.Title)
		})
	return cfg, err
}

func collect[T any](ctx context.Context, s *Store, q string, scan func(pgx.Rows) (T, error)) ([]T, error) {
	rows, err := s.pool.Query(ctx, q)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []T{}
	for rows.Next() {
		v, err := scan(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, v)
	}
	return out, rows.Err()
}

// SiteSettings — то, что администратор редактирует в разделе «Настройки».
type SiteSettings struct {
	Calc         domain.CalcSettings  `json:"calc"`
	StorageKinds []domain.StorageKind `json:"storageKinds"`
	Specs        []domain.Spec        `json:"specs"`
}

// SaveSettings атомарно сохраняет калькулятор, список накопителей и характеристики.
func (s *Store) SaveSettings(ctx context.Context, adminID int64, st SiteSettings) error {
	return s.inTx(ctx, func(tx pgx.Tx) error {
		terms := make([]int16, len(st.Calc.Terms))
		for i, t := range st.Calc.Terms {
			terms[i] = int16(t)
		}
		c := st.Calc
		if _, err := tx.Exec(ctx, `
			UPDATE calc_settings SET default_fee = $1, fee_step = $2, default_price = $3, price_step = $4,
			       terms = $5, default_term = $6, max_term_years = $7, updated_at = now(), updated_by = $8
			WHERE id = 1`,
			c.DefaultFee, c.FeeStep, c.DefaultPrice, c.PriceStep, terms, c.DefaultTerm, c.MaxTermYears, adminID); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `DELETE FROM storage_kind`); err != nil {
			return err
		}
		for i, k := range st.StorageKinds {
			if _, err := tx.Exec(ctx, `
				INSERT INTO storage_kind (code, label, connection, note, sort)
				VALUES ($1, $2, $3, $4, $5)`, k.Code, k.Label, k.Connection, k.Note, (i+1)*10); err != nil {
				return err
			}
		}
		if _, err := tx.Exec(ctx, `DELETE FROM device_spec`); err != nil {
			return err
		}
		for i, sp := range st.Specs {
			if _, err := tx.Exec(ctx, `INSERT INTO device_spec (label, value, preliminary, sort) VALUES ($1, $2, $3, $4)`,
				sp.Label, sp.Value, sp.Preliminary, (i+1)*10); err != nil {
				return err
			}
		}
		_, err := tx.Exec(ctx, `INSERT INTO audit_log (admin_id, action, entity) VALUES ($1, 'settings.update', 'settings')`, adminID)
		return err
	})
}
