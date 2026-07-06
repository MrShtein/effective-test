package api

import (
	"net/http"

	m "effective-test/internal/api/handler/middleware"
	"effective-test/internal/api/handler/subscription/create"
	"effective-test/internal/api/handler/subscription/get"
	"effective-test/internal/api/handler/subscription/list"
	"effective-test/internal/api/handler/subscription/remove"
	"effective-test/internal/api/handler/subscription/total"
	"effective-test/internal/api/handler/subscription/update"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
)

type subscriptionService interface {
	create.Creator
	get.Getter
	list.Lister
	remove.Remover
	total.Calculator
	update.Updater
}

func MountMiddlewares(r chi.Router) chi.Router {
	r.Use(middleware.RealIP)
	r.Use(m.RequestLogger)
	r.Use(middleware.Recoverer)

	return r
}

func MountSubscriptionRoutes(prefix string, router chi.Router, service subscriptionService) chi.Router {
	router.Group(func(r chi.Router) {
		r.Get(prefix+"/health", func(w http.ResponseWriter, _ *http.Request) {
			w.WriteHeader(http.StatusOK)
		})
		r.Post(prefix, create.New(service))
		r.Get(prefix, list.New(service))
		r.Get(prefix+"/total-cost", total.New(service))
		r.Get(prefix+"/{id}", get.New(service))
		r.Put(prefix+"/{id}", update.New(service))
		r.Delete(prefix+"/{id}", remove.New(service))
	})

	return router
}
