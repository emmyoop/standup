package app

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"sync"

	"github.com/emmyoop/standup/internal/config"
	"github.com/emmyoop/standup/internal/reminder"
	"github.com/emmyoop/standup/internal/web"
)

type App struct {
	configPath string

	mu        sync.RWMutex
	rawConfig []byte
	engine    *reminder.Engine
	server    *http.Server
}

func New(configPath string, cfg config.Config, raw []byte) *App {
	engine := reminder.New(cfg)
	return &App{
		configPath: configPath,
		rawConfig:  raw,
		engine:     engine,
		server: &http.Server{
			Addr: fmt.Sprintf("127.0.0.1:%d", cfg.DashboardPort),
		},
	}
}

func (a *App) Run(ctx context.Context) error {
	server := &web.Server{
		ConfigPath: a.configPath,
		RawConfig: func() []byte {
			a.mu.RLock()
			defer a.mu.RUnlock()
			return append([]byte(nil), a.rawConfig...)
		},
		State: a.engine,
		OnSave: func(body []byte) error {
			cfg, err := config.Save(a.configPath, body)
			if err != nil {
				return err
			}
			a.mu.Lock()
			a.rawConfig = append([]byte(nil), body...)
			a.mu.Unlock()
			a.engine.ReplaceConfig(cfg)
			return nil
		},
	}
	a.server.Handler = server.Handler()

	go a.engine.Run(ctx)

	go func() {
		<-ctx.Done()
		_ = a.server.Shutdown(context.Background())
	}()

	log.Printf("dashboard available at http://%s", a.server.Addr)
	if err := a.server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		return err
	}
	return nil
}
