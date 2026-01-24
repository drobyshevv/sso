--003_add_default_app.up.sql
INSERT INTO apps (id, name, secret)
VALUES
(1, 'default-web-app', 'web-app-secret-key'),
(2, 'mobile-app', 'mobile-app-secret-key'),
(3, 'admin-panel', 'admin-panel-secret-key')
ON CONFLICT (id) DO NOTHING;