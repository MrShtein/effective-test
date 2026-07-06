package api

import (
	"net/http"

	m "effective-test/internal/api/handler/middleware"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
)

func MountMiddlewares(r chi.Router) chi.Router {
	r.Use(middleware.RealIP)
	r.Use(m.RequestLogger)
	r.Use(middleware.Recoverer)

	return r
}

func MountSubscriptionRoutes(prefix string, router chi.Router) chi.Router {
	router.Group(func(r chi.Router) {
		r.Get(prefix+"/health", func(w http.ResponseWriter, _ *http.Request) {
			w.WriteHeader(http.StatusOK)
		})
	})

	return router
}
