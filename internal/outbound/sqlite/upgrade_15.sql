PRAGMA defer_foreign_keys = ON;
UPDATE types  SET group_id = -(group_id + 1) WHERE group_id >= 2;
UPDATE groups SET id = -(id + 1) WHERE id >= 2;
UPDATE types  SET group_id = -group_id WHERE group_id < 0;
UPDATE groups SET id = -id WHERE id < 0;
INSERT INTO groups (id, name, tab) VALUES (2, 'Camisas de time', 'Roupas');
INSERT INTO types (name, group_id) VALUES
	('Camiseta', 1),
	('Camisa de futebol', 2),
	('Regata de basquete', 2),
	('Camisa de beisebol', 2)
	ON CONFLICT (name) DO UPDATE SET group_id = excluded.group_id;
UPDATE pieces SET type_id = (SELECT id FROM types WHERE name = CASE
	WHEN number <= 82 THEN 'Camisa de futebol'
	WHEN number <= 90 THEN 'Regata de basquete'
	ELSE 'Camisa de beisebol' END)
WHERE closet_id = (SELECT closet_id FROM pieces WHERE number = 49 AND name = 'Camisa do Inter 2003 nº 9')
	AND type_id = (SELECT id FROM types WHERE name = 'Camisa')
	AND (number BETWEEN 49 AND 64 OR number IN (72, 73, 74, 76) OR number BETWEEN 78 AND 91);
