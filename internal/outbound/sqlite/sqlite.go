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
	"time"

	"github.com/ggoulart/fashion-agent/internal/domain"
	_ "modernc.org/sqlite" // pure Go, so the image needs no C library
)

type Store struct{ db *sql.DB }

var _ domain.Pieces = (*Store)(nil)

// migrations[i] takes the database from version i to i+1. Never change one that
// has been released: add another.
var migrations = []string{`
CREATE TABLE pieces (
	n        INTEGER PRIMARY KEY AUTOINCREMENT,
	name     TEXT NOT NULL,
	type     TEXT NOT NULL,
	color    TEXT NOT NULL,
	weather  TEXT NOT NULL,
	occasion TEXT NOT NULL,
	brand    TEXT NOT NULL,
	doubt    TEXT NOT NULL,
	photos   TEXT NOT NULL, -- JSON array of photo IDs
	removed  INTEGER NOT NULL
) STRICT;
CREATE TABLE changes (
	id        INTEGER PRIMARY KEY AUTOINCREMENT,
	n         INTEGER NOT NULL REFERENCES pieces(n),
	at        TEXT NOT NULL,
	who       TEXT NOT NULL,
	action    TEXT NOT NULL,
	before    TEXT, -- JSON piece, NULL on creation
	after     TEXT NOT NULL
) STRICT;
CREATE INDEX changes_by_piece ON changes(n, id);`,

	`
ALTER TABLE pieces ADD COLUMN link TEXT NOT NULL DEFAULT '';
ALTER TABLE pieces ADD COLUMN link_text TEXT NOT NULL DEFAULT '';`,
}

// piece fixes the JSON written to the history, whatever happens to the
// domain's names. Its fields must match domain.Piece.
type piece struct {
	N        int64    `json:"n"`
	Name     string   `json:"name"`
	Type     string   `json:"type"`
	Color    string   `json:"color"`
	Weather  string   `json:"weather"`
	Occasion string   `json:"occasion"`
	Brand    string   `json:"brand"`
	Doubt    string   `json:"doubt"`
	Link     string   `json:"link"`
	LinkText string   `json:"link_text"`
	Photos   []string `json:"photos"`
	Removed  bool     `json:"removed"`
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

func (s *Store) migrate() error {
	return s.tx(context.Background(), func(tx *sql.Tx) error {
		var v int
		if err := tx.QueryRow("PRAGMA user_version").Scan(&v); err != nil {
			return err
		}
		if v > len(migrations) {
			return fmt.Errorf("database version %d is newer than this program", v)
		}
		for ; v < len(migrations); v++ {
			if _, err := tx.Exec(migrations[v]); err != nil {
				return fmt.Errorf("migrate to version %d: %w", v+1, err)
			}
		}
		_, err := tx.Exec(fmt.Sprintf("PRAGMA user_version = %d", v))
		return err
	})
}

const (
	selectPieces  = "SELECT n, name, type, color, weather, occasion, brand, doubt, link, link_text, photos, removed FROM pieces"
	selectChanges = "SELECT id, at, who, action, before, after FROM changes"
)

func (s *Store) List(ctx context.Context, removed bool) ([]domain.Piece, error) {
	rows, err := s.db.QueryContext(ctx, selectPieces+" WHERE removed = ? ORDER BY n", removed)
	return collect(rows, err, scanPiece)
}

func (s *Store) History(ctx context.Context, n int64, limit int) ([]domain.Change, error) {
	rows, err := s.db.QueryContext(ctx, selectChanges+" WHERE ?1 = 0 OR n = ?1 ORDER BY id DESC LIMIT ?2", n, limit)
	return collect(rows, err, scanChange)
}

func (s *Store) FindChange(ctx context.Context, id int64) (domain.Change, error) {
	c, err := scanChange(s.db.QueryRowContext(ctx, selectChanges+" WHERE id = ?", id))
	if errors.Is(err, sql.ErrNoRows) {
		return c, domain.ErrChangeNotFound
	}
	return c, err
}

func (s *Store) Create(ctx context.Context, c domain.Change) (domain.Change, error) {
	err := s.tx(ctx, func(tx *sql.Tx) error {
		p := c.After
		res, err := tx.ExecContext(ctx, `INSERT INTO pieces
			(name, type, color, weather, occasion, brand, doubt, link, link_text, photos, removed) VALUES (?,?,?,?,?,?,?,?,?,?,?)`,
			p.Name, p.Type, p.Color, p.Weather, p.Occasion, p.Brand, p.Doubt, p.Link, p.LinkText, toJSON(p.Photos), p.Removed)
		if err != nil {
			return err
		}
		if c.After.N, err = res.LastInsertId(); err != nil {
			return err
		}
		return record(ctx, tx, &c)
	})
	return c, err
}

func (s *Store) Update(ctx context.Context, n int64, decide func(domain.Piece) (domain.Change, error)) (c domain.Change, err error) {
	err = s.tx(ctx, func(tx *sql.Tx) error {
		now, err := scanPiece(tx.QueryRowContext(ctx, selectPieces+" WHERE n = ?", n))
		if errors.Is(err, sql.ErrNoRows) {
			return domain.ErrPieceNotFound
		} else if err != nil {
			return err
		}
		if c, err = decide(now); err != nil {
			return err
		}
		p := c.After
		if _, err := tx.ExecContext(ctx, `UPDATE pieces SET name=?, type=?, color=?, weather=?, occasion=?, brand=?,
			doubt=?, link=?, link_text=?, photos=?, removed=? WHERE n=?`,
			p.Name, p.Type, p.Color, p.Weather, p.Occasion, p.Brand, p.Doubt, p.Link, p.LinkText, toJSON(p.Photos), p.Removed, n); err != nil {
			return err
		}
		return record(ctx, tx, &c)
	})
	return c, err
}

func record(ctx context.Context, tx *sql.Tx, c *domain.Change) error {
	var before any
	if c.Before != nil {
		before = toJSON(piece(*c.Before))
	}
	res, err := tx.ExecContext(ctx, "INSERT INTO changes (n, at, who, action, before, after) VALUES (?,?,?,?,?,?)",
		c.After.N, c.When.UTC().Format(time.RFC3339), c.Who, string(c.Action), before, toJSON(piece(c.After)))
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
	var photos string
	if err = r.Scan(&p.N, &p.Name, &p.Type, &p.Color, &p.Weather, &p.Occasion, &p.Brand, &p.Doubt, &p.Link, &p.LinkText, &photos, &p.Removed); err != nil {
		return p, err
	}
	return p, json.Unmarshal([]byte(photos), &p.Photos)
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
	return domain.Piece(p), err
}

func toJSON(v any) string {
	b, err := json.Marshal(v)
	if err != nil {
		panic(err) // only plain structs and strings get here
	}
	return string(b)
}
