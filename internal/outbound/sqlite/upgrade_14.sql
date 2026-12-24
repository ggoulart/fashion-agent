PRAGMA defer_foreign_keys = ON;
UPDATE types  SET group_id = -(group_id + 3) WHERE group_id >= 8;
UPDATE groups SET id = -(id + 3) WHERE id >= 8;
UPDATE types  SET group_id = -group_id WHERE group_id < 0;
UPDATE groups SET id = -id WHERE id < 0;
UPDATE groups SET name = 'Tênis' WHERE id = 7;
INSERT INTO groups (id, name, tab) VALUES
	(8, 'Botas', 'Calçados'),
	(9, 'Sapatos e saltos', 'Calçados'),
	(10, 'Sandálias e chinelos', 'Calçados');
INSERT OR IGNORE INTO types (name, group_id) VALUES ('Sandália', 7), ('Sapato', 7);
UPDATE types SET group_id = CASE name
	WHEN 'Bota' THEN 8
	WHEN 'Chinelo' THEN 10
	WHEN 'Sandália' THEN 10
	ELSE 9 END
WHERE group_id = 7 AND name <> 'Tênis';
