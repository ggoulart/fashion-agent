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
