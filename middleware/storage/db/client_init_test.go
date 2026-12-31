package db_test

import (
	"encoding/json"
	"testing"

	"github.com/lazygophers/lrpc/middleware/storage/db"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"
)

func TestNewPreparedStatements(t *testing.T) {
	for _, tc := range []struct {
		name    string
		options string
		enabled bool
		limit   int
	}{
		{"default", `{}`, true, 0},
		{"disabled", `{"prepare_stmt":false,"prepare_stmt_max_size":1}`, false, 0},
		{"size only", `{"prepare_stmt_max_size":1}`, true, 1},
		{"explicitly enabled", `{"prepare_stmt":true,"prepare_stmt_max_size":2}`, true, 2},
		{"negative size", `{"prepare_stmt_max_size":-1}`, true, 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			cfg := db.Config{Type: db.Sqlite, Address: t.TempDir(), Name: "prepared"}
			require.NoError(t, json.Unmarshal([]byte(tc.options), &cfg))
			client, err := db.New(&cfg)
			require.NoError(t, err)
			t.Cleanup(func() { require.NoError(t, client.Close()) })

			conn := client.Database()
			cache, enabled := conn.ConnPool.(*gorm.PreparedStmtDB)
			require.Equal(t, tc.enabled, enabled)
			require.Equal(t, tc.limit, conn.PrepareStmtMaxSize)

			for _, query := range []string{"SELECT 1", "SELECT 2"} {
				require.NoError(t, client.Database().Exec(query).Error)
			}
			if enabled {
				keys := cache.Stmts.Keys()
				require.Contains(t, keys, "SELECT 2")
				if tc.limit == 1 {
					require.NotContains(t, keys, "SELECT 1")
				} else {
					require.Contains(t, keys, "SELECT 1")
				}
			}
		})
	}
}
