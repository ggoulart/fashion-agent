PRAGMA defer_foreign_keys = ON;
CREATE TABLE groups (
	id   INTEGER PRIMARY KEY,
	name TEXT NOT NULL UNIQUE,
	tab  TEXT NOT NULL
) STRICT;
INSERT INTO groups (id, name, tab) VALUES
	(1, 'Blusas e camisas', 'Roupas'),
	(2, 'Vestidos', 'Roupas'),
	(3, 'Saias e shorts', 'Roupas'),
	(4, 'Calças', 'Roupas'),
	(5, 'Casacos', 'Roupas'),
	(6, 'Meias', 'Roupas'),
	(7, 'Calçados', 'Calçados'),
	(8, 'Acessórios', 'Acessórios');
CREATE TEMP TABLE old_types AS SELECT id, name FROM types;
DROP TABLE types;
CREATE TABLE types (
	id       INTEGER PRIMARY KEY,
	name     TEXT NOT NULL UNIQUE,
	group_id INTEGER NOT NULL REFERENCES groups(id)
) STRICT;
INSERT INTO types (id, name, group_id)
SELECT o.id, o.name, g.column2 FROM old_types o LEFT JOIN (VALUES
	('Blusa', 1),
	('Top', 1),
	('Tricô', 1),
	('Camisa', 1),
	('Camiseta', 1),
	('Polo', 1),
	('Regata', 1),
	('Suéter', 1),
	('Vestido', 2),
	('Macacão', 2),
	('Saia', 3),
	('Shorts', 3),
	('Short-saia', 3),
	('Bermuda', 3),
	('Calça', 4),
	('Legging', 4),
	('Jeans', 4),
	('Agasalho', 5),
	('Blazer', 5),
	('Casaco', 5),
	('Jaqueta', 5),
	('Moletom', 5),
	('Colete', 5),
	('Terno', 5),
	('Meia', 6),
	('Meia-calça', 6),
	('Tênis', 7),
	('Bota', 7),
	('Salto', 7),
	('Chinelo', 7),
	('Sandália', 7),
	('Sapato', 7),
	('Sapatilha', 7),
	('Relógio', 8),
	('Boné', 8),
	('Óculos', 8),
	('Bolsa', 8),
	('Cinto', 8),
	('Chapéu', 8),
	('Gorro', 8),
	('Cachecol', 8),
	('Luva', 8),
	('Gravata', 8),
	('Mochila', 8),
	('Carteira', 8),
	('Colar', 8),
	('Pulseira', 8),
	('Brinco', 8),
	('Anel', 8),
	('Sapato social', 7)
) g ON g.column1 = o.name;
DROP TABLE old_types;
