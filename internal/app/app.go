package app

import (
	"context"
	"errors"
	"net/http"

	"effective-test/cmd/api/config"
	"effective-test/internal/api"
	"effective-test/pkg/logger"

	"github.com/go-chi/chi/v5"
	"go.uber.org/zap"
)

type API struct {
	httpServer *http.Server
}

func New() *API {
	return &API{}
}

func (a *API) WithHTTPServer(s *http.Server) {
	a.httpServer = s
}

func (a *API) Run(pctx context.Context, cfg config.Config) error {
	chiRouter := chi.NewRouter()

	api.MountMiddlewares(chiRouter)
	api.MountSubscriptionRoutes("/api/v1/subscriptions", chiRouter)

	a.httpServer.Handler = chiRouter

	go func() {
		logger.Info(pctx, "server run", zap.String("host_and_port", a.httpServer.Addr))
		if err := a.httpServer.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			logger.Fatal(pctx, err)
		}
	}()

	<-pctx.Done()

	shutdownCtx, cancel := context.WithTimeout(context.Background(), cfg.HTTPConfig.HTTPShutdownTimeout)
	defer cancel()

	if err := a.httpServer.Shutdown(shutdownCtx); err != nil {
		return err
	}

	return nil
}

func (a *API) IsReady() error {
	if a.httpServer == nil {
		return errors.New("http server cannot be nil")
	}

	return nil
}
