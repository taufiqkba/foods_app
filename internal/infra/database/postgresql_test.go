package database

import (
	"testing"

	_ "github.com/lib/pq"
	"github.com/stretchr/testify/require"
	"github.com/taufiqkba/foods_app/internal/config"
)

func init() {
	err := config.LoadConfig("../../../config.test.yml")
	if err != nil {
		panic(err)
	}
}

func TestConnectPostgresql(t *testing.T) {
	cfg := config.GetConfig()

	db, err := ConnnectPostgres(cfg.DB)
	require.Nil(t, err)
	require.NotNil(t, db)
}
