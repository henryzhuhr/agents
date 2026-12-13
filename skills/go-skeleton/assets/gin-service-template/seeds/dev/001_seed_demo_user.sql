-- Local development only. Preserve an existing user.
INSERT INTO t_user (id, name)
SELECT 1, 'Alice' WHERE NOT EXISTS (SELECT 1 FROM t_user WHERE id = 1);
