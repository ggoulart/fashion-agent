CREATE TABLE wears (
	piece_id INTEGER NOT NULL REFERENCES pieces(id),
	day      TEXT NOT NULL CHECK (day IS date(day)),
	look_id  INTEGER REFERENCES looks(id),
	PRIMARY KEY (piece_id, day)
) STRICT, WITHOUT ROWID;
