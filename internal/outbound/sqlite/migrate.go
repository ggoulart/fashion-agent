package sqlite

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"regexp"
	"strconv"
	"strings"

	"github.com/ggoulart/fashion-agent/internal/domain"
)

// migrations[i] takes the database from version i to i+1. Never change the
// tables one of them creates after it is released: add another.
var migrations = []func(context.Context, *sql.Tx) error{
	script(`
CREATE TABLE pieces (
	n        INTEGER PRIMARY KEY AUTOINCREMENT,
	name     TEXT NOT NULL,
	type     TEXT NOT NULL,
	color    TEXT NOT NULL,
	weather  TEXT NOT NULL,
	occasion TEXT NOT NULL,
	brand    TEXT NOT NULL,
	doubt    TEXT NOT NULL,
	photos   TEXT NOT NULL,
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
CREATE INDEX changes_by_piece ON changes(n, id);`),

	script(`
ALTER TABLE pieces ADD COLUMN link TEXT NOT NULL DEFAULT '';
ALTER TABLE pieces ADD COLUMN link_text TEXT NOT NULL DEFAULT '';`),

	textToCategories,

	script(`
CREATE TABLE piece_details (
	n     INTEGER NOT NULL REFERENCES pieces(n),
	label TEXT NOT NULL,
	value TEXT NOT NULL,
	PRIMARY KEY (n, label)
) STRICT, WITHOUT ROWID;
ALTER TABLE pieces ADD COLUMN official INTEGER NOT NULL DEFAULT 0; -- the first photo is the shop's`),

	priceOutOfLinkText,

	// The references to pieces(n) follow the new name by themselves.
	script(`
ALTER TABLE pieces RENAME COLUMN n TO id;
ALTER TABLE changes RENAME COLUMN n TO piece_id;
ALTER TABLE photos RENAME COLUMN n TO piece_id;
ALTER TABLE piece_details RENAME COLUMN n TO piece_id;
ALTER TABLE piece_colors RENAME COLUMN n TO piece_id;
ALTER TABLE piece_weathers RENAME COLUMN n TO piece_id;
ALTER TABLE piece_occasions RENAME COLUMN n TO piece_id;
UPDATE changes SET before = json_remove(json_set(before, '$.id', before ->> 'n'), '$.n') WHERE before ->> 'n' IS NOT NULL;
UPDATE changes SET after = json_remove(json_set(after, '$.id', after ->> 'n'), '$.n') WHERE after ->> 'n' IS NOT NULL;`),

	// Whatever was there before belongs to the first closet, to be renamed.
	script(`
CREATE TABLE closets (
	id   INTEGER PRIMARY KEY,
	slug TEXT NOT NULL UNIQUE,
	name TEXT NOT NULL
) STRICT;
CREATE TABLE users (
	email     TEXT PRIMARY KEY, -- as verified by the login
	closet_id INTEGER NOT NULL REFERENCES closets(id)
) STRICT, WITHOUT ROWID;
ALTER TABLE pieces ADD COLUMN closet_id INTEGER REFERENCES closets(id);
ALTER TABLE pieces ADD COLUMN number INTEGER; -- the ID people see
INSERT INTO closets (id, slug, name) SELECT 1, 'principal', 'Closet' WHERE EXISTS (SELECT 1 FROM pieces);
UPDATE pieces SET closet_id = 1, number = id;
CREATE UNIQUE INDEX pieces_by_number ON pieces(closet_id, number);`),
}

func (s *Store) migrate() error {
	ctx := context.Background()
	return s.tx(ctx, func(tx *sql.Tx) error {
		var v int
		if err := tx.QueryRow("PRAGMA user_version").Scan(&v); err != nil {
			return err
		}
		if v > len(migrations) {
			return fmt.Errorf("database version %d is newer than this program", v)
		}
		for ; v < len(migrations); v++ {
			if err := migrations[v](ctx, tx); err != nil {
				return fmt.Errorf("migrate to version %d: %w", v+1, err)
			}
		}
		_, err := tx.Exec(fmt.Sprintf("PRAGMA user_version = %d", v))
		return err
	})
}

func script(s string) func(context.Context, *sql.Tx) error {
	return func(ctx context.Context, tx *sql.Tx) error {
		_, err := tx.ExecContext(ctx, s)
		return err
	}
}

// textToCategories moves type, brand, colors, weathers, occasions and photos
// out of the text columns of pieces, and rewrites the history to match.
func textToCategories(ctx context.Context, tx *sql.Tx) error {
	if err := script(`
CREATE TABLE types     (id INTEGER PRIMARY KEY, name TEXT NOT NULL UNIQUE) STRICT;
CREATE TABLE brands    (id INTEGER PRIMARY KEY, name TEXT NOT NULL UNIQUE) STRICT;
CREATE TABLE colors    (id INTEGER PRIMARY KEY, name TEXT NOT NULL UNIQUE) STRICT;
CREATE TABLE weathers  (id INTEGER PRIMARY KEY, name TEXT NOT NULL UNIQUE) STRICT;
CREATE TABLE occasions (id INTEGER PRIMARY KEY, name TEXT NOT NULL UNIQUE) STRICT;

CREATE TABLE piece_colors (
	n        INTEGER NOT NULL REFERENCES pieces(n),
	color_id INTEGER NOT NULL REFERENCES colors(id),
	position INTEGER NOT NULL,
	PRIMARY KEY (n, color_id)
) STRICT, WITHOUT ROWID;
CREATE TABLE piece_weathers (
	n          INTEGER NOT NULL REFERENCES pieces(n),
	weather_id INTEGER NOT NULL REFERENCES weathers(id),
	position   INTEGER NOT NULL,
	PRIMARY KEY (n, weather_id)
) STRICT, WITHOUT ROWID;
CREATE TABLE piece_occasions (
	n           INTEGER NOT NULL REFERENCES pieces(n),
	occasion_id INTEGER NOT NULL REFERENCES occasions(id),
	position    INTEGER NOT NULL,
	PRIMARY KEY (n, occasion_id)
) STRICT, WITHOUT ROWID;
CREATE TABLE photos (
	id       TEXT NOT NULL, -- names the file; one photo may show several pieces
	n        INTEGER NOT NULL REFERENCES pieces(n),
	position INTEGER NOT NULL,
	PRIMARY KEY (n, id)
) STRICT, WITHOUT ROWID;

ALTER TABLE pieces ADD COLUMN type_id INTEGER REFERENCES types(id);
ALTER TABLE pieces ADD COLUMN brand_id INTEGER REFERENCES brands(id);`)(ctx, tx); err != nil {
		return err
	}

	rows, err := tx.QueryContext(ctx, `SELECT json_object('n', n, 'type', type, 'color', color, 'weather', weather,
		'occasion', occasion, 'brand', brand, 'photos', json(photos)) FROM pieces ORDER BY n`)
	pieces, err := collect(rows, err, func(s scanner) (j string, err error) { return j, s.Scan(&j) })
	if err != nil {
		return err
	}
	for _, j := range pieces {
		p, err := fromTextPiece(j)
		if err != nil {
			return err
		}
		r, err := resolve(ctx, tx, &p)
		if err != nil {
			return err
		}
		if _, err := tx.ExecContext(ctx, "UPDATE pieces SET type_id = ?, brand_id = ? WHERE n = ?", r.typeID, r.brandID, p.ID); err != nil {
			return err
		}
		if err := saveLists(ctx, tx, "n", p.ID, r, p.Photos); err != nil {
			return err
		}
	}

	type entry struct {
		id     int64
		before sql.NullString
		after  string
	}
	rows, err = tx.QueryContext(ctx, "SELECT id, before, after FROM changes ORDER BY id")
	entries, err := collect(rows, err, func(s scanner) (e entry, err error) { return e, s.Scan(&e.id, &e.before, &e.after) })
	if err != nil {
		return err
	}
	convert := func(j string) (string, error) {
		p, err := fromTextPiece(j)
		if err != nil {
			return "", err
		}
		_, err = resolve(ctx, tx, &p)
		return toJSON(piece(p)), err
	}
	for _, e := range entries {
		if e.before.Valid {
			if e.before.String, err = convert(e.before.String); err != nil {
				return err
			}
		}
		if e.after, err = convert(e.after); err != nil {
			return err
		}
		if _, err := tx.ExecContext(ctx, "UPDATE changes SET before = ?, after = ? WHERE id = ?", e.before, e.after, e.id); err != nil {
			return err
		}
	}

	return script(`
ALTER TABLE pieces DROP COLUMN type;
ALTER TABLE pieces DROP COLUMN color;
ALTER TABLE pieces DROP COLUMN weather;
ALTER TABLE pieces DROP COLUMN occasion;
ALTER TABLE pieces DROP COLUMN brand;
ALTER TABLE pieces DROP COLUMN photos;`)(ctx, tx)
}

// linkPrice matches "Product · €31,50 (antes €42)": the product, euros and cents.
var linkPrice = regexp.MustCompile(`^(.+?) · €(\d{1,5})(?:,(\d{2}))?(?: \((?:antes|preço cheio) €[\d,]+\))?$`)

// priceOutOfLinkText gives the price its own column, NULL when unknown, and
// rewrites the history to match.
func priceOutOfLinkText(ctx context.Context, tx *sql.Tx) error {
	if err := script("ALTER TABLE pieces ADD COLUMN price_cents INTEGER CHECK (price_cents > 0)")(ctx, tx); err != nil {
		return err
	}
	texts := `SELECT link_text FROM pieces
		UNION SELECT before ->> 'link_text' FROM changes WHERE before ->> 'link_text' IS NOT NULL
		UNION SELECT after ->> 'link_text' FROM changes WHERE after ->> 'link_text' IS NOT NULL`
	rows, err := tx.QueryContext(ctx, texts)
	all, err := collect(rows, err, func(s scanner) (t string, err error) { return t, s.Scan(&t) })
	if err != nil {
		return err
	}
	for _, old := range all {
		m := linkPrice.FindStringSubmatch(old)
		if m == nil {
			continue
		}
		cents, err := strconv.ParseInt(m[2]+(m[3] + "00")[:2], 10, 64)
		if err != nil {
			return err
		}
		if cents == 0 {
			continue
		}
		for _, q := range []string{
			"UPDATE pieces SET link_text = ?1, price_cents = ?2 WHERE link_text = ?3",
			"UPDATE changes SET before = json_set(before, '$.link_text', ?1, '$.price_cents', ?2) WHERE before ->> 'link_text' = ?3",
			"UPDATE changes SET after = json_set(after, '$.link_text', ?1, '$.price_cents', ?2) WHERE after ->> 'link_text' = ?3",
		} {
			if _, err := tx.ExecContext(ctx, q, m[1], cents, old); err != nil {
				return err
			}
		}
	}
	return nil
}

// fromTextPiece reads a piece as written up to version 2, where "Preto e
// branco" and "Calor, frio" were single texts.
func fromTextPiece(j string) (domain.Piece, error) {
	var old struct {
		N                                                        int64
		Name, Type, Color, Weather, Occasion, Brand, Doubt, Link string
		LinkText                                                 string `json:"link_text"`
		Photos                                                   []string
		Removed                                                  bool
	}
	err := json.Unmarshal([]byte(j), &old)
	if old.Photos == nil {
		old.Photos = []string{}
	}
	return domain.Piece{
		ID: old.N, Name: old.Name, Type: old.Type, Brand: old.Brand, Doubt: old.Doubt, Link: old.Link, LinkText: old.LinkText,
		Colors:    domain.Categories(strings.ReplaceAll(old.Color, " e ", ",")),
		Weathers:  domain.Categories(old.Weather),
		Occasions: domain.Categories(old.Occasion),
		Photos:    old.Photos, Removed: old.Removed,
	}, err
}
