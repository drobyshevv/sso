--002_add_is_admin_column_to_users_tbl.down.sql
ALTER TABLE users
DROP COLUMN is_admin;