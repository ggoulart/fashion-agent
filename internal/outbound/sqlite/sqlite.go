// Package sqlite keeps the pieces and their history in a SQLite file.
package sqlite

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"path/filepath"
	"reflect"
	"time"

	"github.com/ggoulart/fashion-agent/internal/domain"
	_ "modernc.org/sqlite" // pure Go, so the image needs no C library
)

type Store struct{ db *sql.DB }

// closet reaches the pieces and history of one closet only: every query below
// filters by its id. The ID of a domain.Piece is the number column; pieces.id
// never leaves this package.
type closet struct {
	*Store
	id int64
}

var _ domain.Pieces = closet{}

func (s *Store) Pieces(closetID int64) domain.Pieces { return closet{s, closetID} }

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
	Details    map[string]string `json:"details"`
	Official   bool              `json:"official"`
	Photos     []string          `json:"photos"`
	Removed    bool              `json:"removed"`
}

// Open opens the database file, creating it if needed.
func Open(path string) (*Store, error) {
	abs, err := filepath.Abs(path)
	if err != nil {
		return nil, err
	}
	q := url.Values{
		"_txlock": {"immediate"},
		"_pragma": {"busy_timeout(5000)", "journal_mode(WAL)", "synchronous(FULL)", "foreign_keys(1)", "temp_store(MEMORY)"},
	}
	db, err := sql.Open("sqlite", (&url.URL{Scheme: "file", Path: abs, RawQuery: q.Encode()}).String())
	if err != nil {
		return nil, err
	}
	db.SetMaxOpenConns(1)
	s := &Store{db: db}
	if err := s.migrate(); err != nil {
		db.Close()
		return nil, fmt.Errorf("open database: %w", err)
	}
	return s, nil
}

func (s *Store) Close() error { return s.db.Close() }

const (
	selectPieces = `SELECT p.number, p.name,
		coalesce((SELECT name FROM types WHERE id = p.type_id), ''),
		(SELECT json_group_array(c.name ORDER BY l.position) FROM piece_colors l JOIN colors c ON c.id = l.color_id WHERE l.piece_id = p.id),
		(SELECT json_group_array(c.name ORDER BY l.position) FROM piece_weathers l JOIN weathers c ON c.id = l.weather_id WHERE l.piece_id = p.id),
		(SELECT json_group_array(c.name ORDER BY l.position) FROM piece_occasions l JOIN occasions c ON c.id = l.occasion_id WHERE l.piece_id = p.id),
		coalesce((SELECT name FROM brands WHERE id = p.brand_id), ''),
		p.doubt, p.link, p.link_text, coalesce(p.price_cents, 0),
		(SELECT json_group_object(label, value) FROM piece_details WHERE piece_id = p.id), p.official,
		(SELECT json_group_array(id ORDER BY position) FROM photos WHERE piece_id = p.id),
		p.removed FROM pieces p WHERE p.closet_id = ?`
	selectChanges = `SELECT c.id, c.at, c.who, c.action, c.before, c.after
		FROM changes c JOIN pieces p ON p.id = c.piece_id WHERE p.closet_id = ?`
)

func (s closet) List(ctx context.Context, removed bool) ([]domain.Piece, error) {
	rows, err := s.db.QueryContext(ctx, selectPieces+" AND p.removed = ? ORDER BY p.number", s.id, removed)
	return collect(rows, err, scanPiece)
}

func (s closet) History(ctx context.Context, number int64, limit int) ([]domain.Change, error) {
	rows, err := s.db.QueryContext(ctx, selectChanges+" AND (? = 0 OR p.number = ?) ORDER BY c.id DESC LIMIT ?", s.id, number, number, limit)
	return collect(rows, err, scanChange)
}

func (s closet) FindChange(ctx context.Context, id int64) (domain.Change, error) {
	c, err := scanChange(s.db.QueryRowContext(ctx, selectChanges+" AND c.id = ?", s.id, id))
	if errors.Is(err, sql.ErrNoRows) {
		return c, domain.ErrChangeNotFound
	}
	return c, err
}

func (s closet) Create(ctx context.Context, c domain.Change) (domain.Change, error) {
	err := s.tx(ctx, func(tx *sql.Tx) error {
		r, err := resolve(ctx, tx, &c.After)
		if err != nil {
			return err
		}
		if err := tx.QueryRowContext(ctx, "SELECT coalesce(max(number), 0) + 1 FROM pieces WHERE closet_id = ?", s.id).Scan(&c.After.ID); err != nil {
			return err
		}
		p := c.After
		res, err := tx.ExecContext(ctx, `INSERT INTO pieces
			(closet_id, number, name, type_id, brand_id, doubt, link, link_text, price_cents, official, removed) VALUES (?,?,?,?,?,?,?,?,nullif(?,0),?,?)`,
			s.id, p.ID, p.Name, r.typeID, r.brandID, p.Doubt, p.Link, p.LinkText, p.PriceCents, p.Official, p.Removed)
		if err != nil {
			return err
		}
		id, err := res.LastInsertId()
		if err != nil {
			return err
		}
		if err := errors.Join(saveLists(ctx, tx, "piece_id", id, r, p.Photos), saveDetails(ctx, tx, id, p.Details)); err != nil {
			return err
		}
		return record(ctx, tx, id, &c)
	})
	return c, err
}

func (s closet) Update(ctx context.Context, number int64, decide func(domain.Piece) (domain.Change, error)) (c domain.Change, err error) {
	err = s.tx(ctx, func(tx *sql.Tx) error {
		var id int64
		now, err := scanPiece(tx.QueryRowContext(ctx, selectPieces+" AND p.number = ?", s.id, number))
		if errors.Is(err, sql.ErrNoRows) {
			return domain.ErrPieceNotFound
		} else if err != nil {
			return err
		}
		if c, err = decide(now); err != nil {
			return err
		}
		if err := tx.QueryRowContext(ctx, "SELECT id FROM pieces WHERE closet_id = ? AND number = ?", s.id, number).Scan(&id); err != nil {
			return err
		}
		r, err := resolve(ctx, tx, &c.After)
		if err != nil {
			return err
		}
		if reflect.DeepEqual(now, c.After) {
			return domain.ErrNoChange
		}
		p := c.After
		if _, err := tx.ExecContext(ctx, `UPDATE pieces SET name=?, type_id=?, brand_id=?,
			doubt=?, link=?, link_text=?, price_cents=nullif(?,0), official=?, removed=? WHERE id=?`,
			p.Name, r.typeID, r.brandID, p.Doubt, p.Link, p.LinkText, p.PriceCents, p.Official, p.Removed, id); err != nil {
			return err
		}
		if err := errors.Join(saveLists(ctx, tx, "piece_id", id, r, p.Photos), saveDetails(ctx, tx, id, p.Details)); err != nil {
			return err
		}
		return record(ctx, tx, id, &c)
	})
	return c, err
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

func (s *Store) tx(ctx context.Context, f func(*sql.Tx) error) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback() // no effect after Commit
	if err := f(tx); err != nil {
		return err
	}
	return tx.Commit()
}

type scanner interface{ Scan(...any) error }

func collect[T any](rows *sql.Rows, err error, scan func(scanner) (T, error)) ([]T, error) {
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

func scanPiece(r scanner) (p domain.Piece, err error) {
	var colors, weathers, occasions, details, photos string
	if err = r.Scan(&p.ID, &p.Name, &p.Type, &colors, &weathers, &occasions, &p.Brand, &p.Doubt, &p.Link, &p.LinkText, &p.PriceCents, &details, &p.Official, &photos, &p.Removed); err != nil {
		return p, err
	}
	return p, errors.Join(
		json.Unmarshal([]byte(colors), &p.Colors),
		json.Unmarshal([]byte(weathers), &p.Weathers),
		json.Unmarshal([]byte(occasions), &p.Occasions),
		json.Unmarshal([]byte(details), &p.Details),
		json.Unmarshal([]byte(photos), &p.Photos))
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
		panic(err) // only plain structs and strings get here
	}
	return string(b)
}
