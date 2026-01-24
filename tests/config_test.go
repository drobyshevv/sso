package tests

import (
	"os"
	"testing"

	"github.com/drobyshevv/sso/internal/config"
	"github.com/stretchr/testify/assert"
)

func TestMustLoad_ValidConfig(t *testing.T) {
	yamlContent := `
env: test
grpc:
  port: 50051
  timeout: 5s
db:
  host: localhost
  port: 5432
  name: testdb
  user: user
  secret: pass
`

	tmpFile, err := os.CreateTemp("", "config-*.yaml")
	assert.NoError(t, err)
	defer os.Remove(tmpFile.Name())

	_, err = tmpFile.Write([]byte(yamlContent))
	assert.NoError(t, err)
	tmpFile.Close()

	os.Setenv("CONFIG_PATH", tmpFile.Name())
	defer os.Unsetenv("CONFIG_PATH")

	cfg := config.MustLoad()

	assert.Equal(t, "test", cfg.Env)
	assert.Equal(t, 50051, cfg.Grpc.Port)
	assert.Equal(t, "localhost", cfg.DB.Host)
}
