UPDATE groups SET name = 'Bolsas' WHERE id = 8;
INSERT INTO groups (id, name, tab) VALUES
	(9, 'Bonés e gorros', 'Acessórios'),
	(10, 'Relógios', 'Acessórios'),
	(11, 'Óculos', 'Acessórios'),
	(12, 'Cintos, cachecóis e luvas', 'Acessórios'),
	(13, 'Outros acessórios', 'Acessórios');
UPDATE types SET group_id = CASE
	WHEN name IN ('Bolsa', 'Mochila', 'Carteira') THEN 8
	WHEN name IN ('Boné', 'Gorro', 'Chapéu') THEN 9
	WHEN name = 'Relógio' THEN 10
	WHEN name = 'Óculos' THEN 11
	WHEN name IN ('Cinto', 'Cachecol', 'Luva') THEN 12
	ELSE 13 END
WHERE group_id = 8;
