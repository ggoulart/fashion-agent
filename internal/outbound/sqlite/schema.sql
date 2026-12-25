CREATE TABLE families (
	id   INTEGER PRIMARY KEY,
	name TEXT NOT NULL UNIQUE
) STRICT;
CREATE TABLE closets (
	id          INTEGER PRIMARY KEY,
	slug        TEXT NOT NULL UNIQUE,
	name        TEXT NOT NULL,
	tshirt_temp INTEGER CHECK (tshirt_temp BETWEEN 5 AND 35),
	family_id   INTEGER REFERENCES families(id)
) STRICT;
CREATE TABLE users (
	email     TEXT PRIMARY KEY,
	closet_id INTEGER NOT NULL REFERENCES closets(id)
) STRICT, WITHOUT ROWID;

CREATE TABLE groups (
	id   INTEGER PRIMARY KEY,
	name TEXT NOT NULL UNIQUE,
	tab  TEXT NOT NULL
) STRICT;
INSERT INTO groups (id, name, tab) VALUES
	(1, 'Blusas e camisas', 'Roupas'),
	(2, 'Camisas de time', 'Roupas'),
	(3, 'Vestidos', 'Roupas'),
	(4, 'Saias e shorts', 'Roupas'),
	(5, 'Calças', 'Roupas'),
	(6, 'Casacos', 'Roupas'),
	(7, 'Meias', 'Roupas'),
	(8, 'Tênis', 'Calçados'),
	(9, 'Botas', 'Calçados'),
	(10, 'Sapatos e saltos', 'Calçados'),
	(11, 'Sandálias e chinelos', 'Calçados'),
	(12, 'Bolsas', 'Acessórios'),
	(13, 'Bonés e gorros', 'Acessórios'),
	(14, 'Relógios', 'Acessórios'),
	(15, 'Óculos', 'Acessórios'),
	(16, 'Cintos, cachecóis e luvas', 'Acessórios'),
	(17, 'Outros acessórios', 'Acessórios');
CREATE TABLE types (
	id       INTEGER PRIMARY KEY,
	name     TEXT NOT NULL UNIQUE,
	group_id INTEGER NOT NULL REFERENCES groups(id)
) STRICT;
CREATE TABLE brands    (id INTEGER PRIMARY KEY, name TEXT NOT NULL UNIQUE) STRICT;
CREATE TABLE colors    (id INTEGER PRIMARY KEY, name TEXT NOT NULL UNIQUE) STRICT;
CREATE TABLE weathers  (id INTEGER PRIMARY KEY, name TEXT NOT NULL UNIQUE) STRICT;
CREATE TABLE occasions (id INTEGER PRIMARY KEY, name TEXT NOT NULL UNIQUE) STRICT;
INSERT INTO weathers (name) VALUES ('Calor'), ('Meia estação'), ('Frio'), ('Camada');

CREATE TABLE pieces (
	id          INTEGER PRIMARY KEY,
	closet_id   INTEGER NOT NULL REFERENCES closets(id),
	number      INTEGER NOT NULL,
	name        TEXT NOT NULL,
	type_id     INTEGER REFERENCES types(id),
	brand_id    INTEGER REFERENCES brands(id),
	doubt       TEXT NOT NULL,
	link        TEXT NOT NULL,
	link_text   TEXT NOT NULL,
	price_cents INTEGER CHECK (price_cents > 0),
	layer       INTEGER CHECK (layer BETWEEN 1 AND 3),
	warmth      INTEGER CHECK (warmth BETWEEN 1 AND 30),
	official    INTEGER NOT NULL,
	removed     INTEGER NOT NULL,
	UNIQUE (closet_id, number)
) STRICT;
CREATE TABLE piece_colors (
	piece_id INTEGER NOT NULL REFERENCES pieces(id),
	color_id INTEGER NOT NULL REFERENCES colors(id),
	position INTEGER NOT NULL,
	PRIMARY KEY (piece_id, color_id)
) STRICT, WITHOUT ROWID;
CREATE TABLE piece_weathers (
	piece_id   INTEGER NOT NULL REFERENCES pieces(id),
	weather_id INTEGER NOT NULL REFERENCES weathers(id),
	position   INTEGER NOT NULL,
	PRIMARY KEY (piece_id, weather_id)
) STRICT, WITHOUT ROWID;
CREATE TABLE piece_occasions (
	piece_id    INTEGER NOT NULL REFERENCES pieces(id),
	occasion_id INTEGER NOT NULL REFERENCES occasions(id),
	position    INTEGER NOT NULL,
	PRIMARY KEY (piece_id, occasion_id)
) STRICT, WITHOUT ROWID;
CREATE TABLE piece_details (
	piece_id INTEGER NOT NULL REFERENCES pieces(id),
	label    TEXT NOT NULL,
	value    TEXT NOT NULL,
	PRIMARY KEY (piece_id, label)
) STRICT, WITHOUT ROWID;
CREATE TABLE photos (
	id       TEXT NOT NULL,
	piece_id INTEGER NOT NULL REFERENCES pieces(id),
	position INTEGER NOT NULL,
	PRIMARY KEY (piece_id, id)
) STRICT, WITHOUT ROWID;

CREATE TABLE looks (
	id        INTEGER PRIMARY KEY,
	closet_id INTEGER NOT NULL REFERENCES closets(id),
	number    INTEGER NOT NULL,
	name      TEXT NOT NULL,
	note      TEXT NOT NULL,
	removed   INTEGER NOT NULL,
	UNIQUE (closet_id, number)
) STRICT;
CREATE TABLE look_pieces (
	look_id  INTEGER NOT NULL REFERENCES looks(id),
	piece_id INTEGER NOT NULL REFERENCES pieces(id),
	position INTEGER NOT NULL,
	PRIMARY KEY (look_id, piece_id)
) STRICT, WITHOUT ROWID;
CREATE TABLE look_occasions (
	look_id     INTEGER NOT NULL REFERENCES looks(id),
	occasion_id INTEGER NOT NULL REFERENCES occasions(id),
	position    INTEGER NOT NULL,
	PRIMARY KEY (look_id, occasion_id)
) STRICT, WITHOUT ROWID;
CREATE TABLE wears (
	piece_id INTEGER NOT NULL REFERENCES pieces(id),
	day      TEXT NOT NULL CHECK (day IS date(day)),
	look_id  INTEGER REFERENCES looks(id),
	PRIMARY KEY (piece_id, day)
) STRICT, WITHOUT ROWID;

CREATE TABLE changes (
	id       INTEGER PRIMARY KEY,
	piece_id INTEGER NOT NULL REFERENCES pieces(id),
	at       TEXT NOT NULL,
	who      TEXT NOT NULL,
	action   TEXT NOT NULL,
	before   TEXT,
	after    TEXT NOT NULL
) STRICT;
CREATE INDEX changes_by_piece ON changes(piece_id, id);
