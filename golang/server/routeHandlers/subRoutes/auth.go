package subroutes

import (
	httpWrapper "chatapp/lib/http"
	handler "chatapp/server/routeHandlers"
	"net/http"

	"github.com/gorilla/mux"
)

func ServeAuthRoutes(r *mux.Router) *mux.Router {

	r.Handle("/signin", httpWrapper.RecoveryAndClean(httpWrapper.NewEnsureAuth(handler.SignIn))).Methods(http.MethodPost)
	r.Handle("/signup", httpWrapper.RecoveryAndClean(httpWrapper.NewEnsureAuth(handler.SignUp))).Methods(http.MethodPost)

	r.Handle("/ssosignin", httpWrapper.RecoveryAndClean(httpWrapper.NewEnsureAuth(handler.SignInWithSSO))).Methods(http.MethodPost)

	return r
}
