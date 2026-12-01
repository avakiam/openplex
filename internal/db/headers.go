package db

import (
	"context"
	"database/sql"
)

// SiteHeader is a response header a website adds to its answers.
type SiteHeader struct {
	DomainID int64  `json:"-"`
	Name     string `json:"name"`
	Value    string `json:"value"`
}

// ListSiteHeaders lists a website's headers in order (nil domainID = every
// website's, used by the edge renderer).
func (db *DB) ListSiteHeaders(ctx context.Context, domainID *int64) ([]*SiteHeader, error) {
	q := `SELECT domain_id, name, value FROM site_headers`
	var args []any
	if domainID != nil {
		q += ` WHERE domain_id = ?`
		args = append(args, *domainID)
	}
	q += ` ORDER BY domain_id, position`
	rows, err := db.sql.QueryContext(ctx, q, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []*SiteHeader{}
	for rows.Next() {
		var h SiteHeader
		if err := rows.Scan(&h.DomainID, &h.Name, &h.Value); err != nil {
			return nil, err
		}
		out = append(out, &h)
	}
	return out, rows.Err()
}

// SetSiteHeaders replaces a website's headers with hs, in that order.
func (db *DB) SetSiteHeaders(ctx context.Context, domainID int64, hs []SiteHeader) error {
	return db.tx(ctx, func(tx *sql.Tx) error {
		if _, err := tx.ExecContext(ctx, `DELETE FROM site_headers WHERE domain_id = ?`, domainID); err != nil {
			return err
		}
		for i, h := range hs {
			if _, err := tx.ExecContext(ctx, `INSERT INTO site_headers (domain_id, position, name, value) VALUES (?,?,?,?)`,
				domainID, i, h.Name, h.Value); err != nil {
				return mapErr(err)
			}
		}
		return nil
	})
}
