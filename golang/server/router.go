package server

import (
	"net/http"

	serverconfig "chatapp/config/serverConfig"
	httpWrapper "chatapp/lib/http"
	"chatapp/server/middleware"
	handler "chatapp/server/routeHandlers"
	subroutes "chatapp/server/routeHandlers/subRoutes"

	"github.com/gorilla/mux"
)

type Router struct {
	*mux.Router
}

func NewRouter() *Router {
	return &Router{mux.NewRouter()}
}

func (r *Router) Initialize() *Router {
	// middlewares
	r.Use(middleware.IPUserAgentMiddleware)

	r.Handle("/healthcheck", httpWrapper.RecoveryAndClean(httpWrapper.NewEnsureAuth(handler.HealthCheck))).Methods(http.MethodGet)

	api_route := r.PathPrefix(serverconfig.API_BASE_PATH).Subrouter()

	authRouter := api_route.PathPrefix("/auth").Subrouter()
	subroutes.ServeAuthRoutes(authRouter)

	return r
}
