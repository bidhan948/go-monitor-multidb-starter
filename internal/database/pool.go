package database

import (
	"context"
	"fmt"
	"time"

	"github.com/bidhan948/go-monitor-multidb-starter/internal/config"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Manager struct {
	Pools map[string]*pgxpool.Pool // key = service name (uppercase)
}

func NewManager(ctx context.Context, cfg config.AppConfig) (*Manager, error) {
	m := &Manager{Pools: map[string]*pgxpool.Pool{}}
	for svc, dbc := range cfg.DBs {
		var dsn string
		if dbc.DSN != "" {
			dsn = dbc.DSN
		} else {
			dsn = config.DSNFromParts(dbc)
		}

		poolCfg, err := pgxpool.ParseConfig(dsn)
		if err != nil {
			return nil, fmt.Errorf("%s: parse dsn: %w", svc, err)
		}
		poolCfg.MaxConns = dbc.MaxConns
		poolCfg.HealthCheckPeriod = 30 * time.Second
		poolCfg.ConnConfig.RuntimeParams["application_name"] = "go-monitor-multidb-starter"

		pool, err := pgxpool.NewWithConfig(ctx, poolCfg)
		if err != nil {
			return nil, fmt.Errorf("%s: new pool: %w", svc, err)
		}

		// quick ping
		cctx, cancel := context.WithTimeout(ctx, 5*time.Second)
		if err := pool.Ping(cctx); err != nil {
			cancel()
			pool.Close()
			return nil, fmt.Errorf("%s: ping failed: %w", svc, err)
		}
		cancel()

		m.Pools[svc] = pool
	}
	return m, nil
}

func (m *Manager) Close() {
	for svc, p := range m.Pools {
		if p != nil {
			p.Close()
		}
		_ = svc
	}
}

func (m *Manager) Pool(svc string) (*pgxpool.Pool, bool) {
	p, ok := m.Pools[svc]
	return p, ok
}
