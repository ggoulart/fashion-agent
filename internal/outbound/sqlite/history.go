package sqlite

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"time"

	"github.com/ggoulart/fashion-agent/internal/domain"
	"github.com/ggoulart/fashion-agent/internal/usecase"
)

type changes struct {
	*Store
	closetID int64
}

var _ usecase.Changes = changes{}

func (s *Store) Changes(closetID int64) usecase.Changes { return changes{s, closetID} }

// piece fixes the JSON written to the history, whatever happens to the
// domain's names. Its fields must match domain.Piece.
type piece struct {
	ID         int64             `json:"id"`
	Name       string            `json:"name"`
	Type       string            `json:"type"`
	Colors     []string          `json:"colors"`
	Weathers   []string          `json:"weathers"`
	Occasions  []string          `json:"occasions"`
	Brand      string            `json:"brand"`
	Doubt      string            `json:"doubt"`
	Link       string            `json:"link"`
	LinkText   string            `json:"link_text"`
	PriceCents int64             `json:"price_cents"`
	Layer      int64             `json:"layer"`
	Warmth     int64             `json:"warmth"`
	Details    map[string]string `json:"details"`
	Official   bool              `json:"official"`
	Photos     []string          `json:"photos"`
	Removed    bool              `json:"removed"`
}

const selectChanges = `SELECT c.id, c.at, c.who, c.action, c.before, c.after
		FROM changes c JOIN pieces p ON p.id = c.piece_id WHERE p.closet_id = ?`

func (s changes) Latest(ctx context.Context, number int64, limit int) ([]domain.Change, error) {
	rows, err := s.db.QueryContext(ctx, selectChanges+" AND (? = 0 OR p.number = ?) ORDER BY c.id DESC LIMIT ?", s.closetID, number, number, limit)
	return collect(rows, err, scanChange)
}

func (s changes) Find(ctx context.Context, id int64) (domain.Change, error) {
	c, err := scanChange(s.db.QueryRowContext(ctx, selectChanges+" AND c.id = ?", s.closetID, id))
	if errors.Is(err, sql.ErrNoRows) {
		return c, domain.ErrChangeNotFound
	}
	return c, err
}

func (s changes) PhotosEverUsed(ctx context.Context) ([]string, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT f.id FROM photos f JOIN pieces p ON p.id = f.piece_id WHERE p.closet_id = ?1
		UNION SELECT j.value FROM changes c JOIN pieces p ON p.id = c.piece_id, json_each(c.after, '$.photos') j
		WHERE p.closet_id = ?1 AND j.type = 'text'`, s.closetID)
	return collect(rows, err, func(r scanner) (id string, err error) { return id, r.Scan(&id) })
}

func record(ctx context.Context, tx *sql.Tx, pieceID int64, c *domain.Change) error {
	var before any
	if c.Before != nil {
		before = toJSON(piece(*c.Before))
	}
	res, err := tx.ExecContext(ctx, "INSERT INTO changes (piece_id, at, who, action, before, after) VALUES (?,?,?,?,?,?)",
		pieceID, c.When.UTC().Format(time.RFC3339), c.Who, string(c.Action), before, toJSON(piece(c.After)))
	if err != nil {
		return err
	}
	c.ID, err = res.LastInsertId()
	return err
}

func scanChange(r scanner) (c domain.Change, err error) {
	var at, after string
	var before sql.NullString
	if err = r.Scan(&c.ID, &at, &c.Who, &c.Action, &before, &after); err != nil {
		return c, err
	}
	if c.When, err = time.Parse(time.RFC3339, at); err != nil {
		return c, err
	}
	if before.Valid {
		p, err := fromJSON(before.String)
		if err != nil {
			return c, err
		}
		c.Before = &p
	}
	c.After, err = fromJSON(after)
	return c, err
}

func fromJSON(s string) (domain.Piece, error) {
	var p piece
	err := json.Unmarshal([]byte(s), &p)
	if p.Details == nil { // written before there were details
		p.Details = map[string]string{}
	}
	return domain.Piece(p), err
}

func toJSON(v any) string {
	b, err := json.Marshal(v)
	if err != nil {
		panic(err)
	}
	return string(b)
}
