package store

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5/pgxpool"
)

type DBstats struct {
	DBName           string   `json:"db_name"`
	ActiveConnection int64    `json:"active_connection"`
	XactCommit       int64    `json:"xact_commit"`
	XactRollback     int64    `json:"xact_rollback"`
	CacheHitRatioPct *float64 `json:"cache_hit_ratio_pct"`
}

const dbStatsSQL = `
SELECT
  current_database() AS db_name,
  sd.numbackends     AS active_connections,
  sd.xact_commit,
  sd.xact_rollback,
  CASE
    WHEN (sd.blks_hit + sd.blks_read) = 0 THEN NULL
    ELSE ROUND(100.0 * sd.blks_hit / (sd.blks_hit + sd.blks_read), 2)
  END AS cache_hit_ratio_pct
FROM pg_stat_database sd
WHERE sd.datname = current_database();
`

func GetDBStats(ctx context.Context, pool *pgxpool.Pool) (*DBstats, error) {
	row := pool.QueryRow(ctx, dbStatsSQL)

	var s DBstats

	if err := row.Scan(&s.DBName, &s.ActiveConnection, &s.XactCommit, &s.XactRollback, &s.CacheHitRatioPct); err != nil {
		return nil, fmt.Errorf("scan db stats: %w", err)
	}

	return &s, nil
}
