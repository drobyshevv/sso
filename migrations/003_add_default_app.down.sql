--003_add_default_app.down.sql
DELETE FROM apps
WHERE id IN (1, 2, 3);