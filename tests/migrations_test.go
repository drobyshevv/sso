package tests

import (
	"database/sql"
	"testing"

	"github.com/golang-migrate/migrate/v4"
	_ "github.com/golang-migrate/migrate/v4/database/postgres"
	_ "github.com/golang-migrate/migrate/v4/source/file"
	_ "github.com/lib/pq"

	"github.com/stretchr/testify/require"
)

func TestMigrations(t *testing.T) {
	dsn := "postgres://ilya:919256@localhost:5432/testDB?sslmode=disable"
	migrationsPath := "../migrations"

	m, err := migrate.New("file://"+migrationsPath, dsn)
	require.NoError(t, err)

	err = m.Up()
	require.NoError(t, err)

	db, err := sql.Open("postgres", dsn)
	require.NoError(t, err)
	defer db.Close()

	var exists bool
	err = db.QueryRow(`
        SELECT EXISTS (
            SELECT FROM information_schema.tables 
            WHERE table_name = 'users'
        );
    `).Scan(&exists)
	require.NoError(t, err)
	require.True(t, exists)

	err = db.QueryRow(`
        SELECT EXISTS (
            SELECT FROM information_schema.tables 
            WHERE table_name = 'apps'
        );
    `).Scan(&exists)
	require.NoError(t, err)
	require.True(t, exists)

	err = db.QueryRow(`
        SELECT EXISTS (
            SELECT column_name 
            FROM information_schema.columns 
            WHERE table_name='users' 
            AND column_name='is_admin'
        );
    `).Scan(&exists)
	require.NoError(t, err)
	require.True(t, exists)

	var count int
	err = db.QueryRow(`
        SELECT COUNT(*) 
        FROM apps 
        WHERE id IN (1, 2, 3)
    `).Scan(&count)
	require.NoError(t, err)
	require.Equal(t, 3, count)

	err = m.Down()
	require.NoError(t, err)
}
