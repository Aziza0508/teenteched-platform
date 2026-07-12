// Package app — общий контекст приложения, передаётся во все хендлеры.
package app

import (
	"teenteched/backend/internal/config"
	"teenteched/backend/internal/storage"
	"teenteched/backend/internal/ws"

	"github.com/jackc/pgx/v5/pgxpool"
)

type App struct {
	Pool  *pgxpool.Pool
	Cfg   config.Config
	Hub   *ws.Hub
	Store storage.Storage
}
