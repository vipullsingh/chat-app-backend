package httpWrapper

import (
	"context"
	"fmt"
	"net/http"
	"net/url"
	"strings"

	authUtils "chatapp/lib/utils/auth"
	responsewriter "chatapp/lib/utils/responseWriter"

	"github.com/go-errors/errors"
)

/*
1) Wrap in Recovery
2) Log the request => host, url, cookies, IP, header, user-agent => go routine
3) set cors =>
4) Auth
5) Mux to handler

*/

// authenticatedHandler is a handler function that also requires a user
type AuthenticatedHandler func(context.Context, http.ResponseWriter, *http.Request)

type EnsureAuth struct {
	handler AuthenticatedHandler
}

func setCorsHeader(w http.ResponseWriter, r *http.Request) {
	ref := r.Header.Get("origin")
	if ref == "" {
		ref = r.Header.Get("referer")
	}

	if ref != "" {
		parsedUrl, err := url.Parse(ref)
		if err == nil {
			host := parsedUrl.Host
			if host == "" {
				fmt.Println(host)
				fmt.Println("Setting CORS Headers ...")
			} else {
				if strings.Contains(host, "localhost") {
					w.Header().Set("Access-Control-Allow-Origin", "https://"+host)
					w.Header().Set("Access-Control-Allow-Credentials", "true")
					return
				}
				needle := "vibify.com"
				domain := host[len(host)-len(needle):]
				if domain == needle {
					w.Header().Set("Access-Control-Allow-Origin", "https://"+host)
					w.Header().Set("Access-Control-Allow-Credentials", "true")
				}
			}
		}
	}
}

func (ea *EnsureAuth) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	setCorsHeader(w, r)

	ctx := r.Context()
	ctx, isUserLoggedIn, _ := authUtils.AuthenticateToken(ctx, r)

	urlPath := r.URL.Path

	if !strings.Contains(urlPath, "/auth/") && urlPath != "/healthcheck" && !isUserLoggedIn {
		responsewriter.SendRCPError(w)
		return
	}

	ctx, isValidSess, _ := authUtils.ValidateSess(ctx, r)
	if urlPath == "/sessapi" && !isValidSess {
		responsewriter.SendSessionError(w)
		return
	}

	ea.handler(ctx, w, r)
}

func NewEnsureAuth(handlerToWrap AuthenticatedHandler) *EnsureAuth {
	return &EnsureAuth{handlerToWrap}
}

func RecoveryAndClean(h http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		//Cleanup - make sure to close the connection properly
		w.Header().Set("Connection", "close")
		defer r.Body.Close()

		defer func() {
			err := recover()
			if err != nil {
				fmt.Println("In RecoveryAndClean()", err) // send email alert here
				fmt.Println(errors.Wrap(err, 2).ErrorStack())

				responsewriter.SendError(w, "InternalServerError", "There was an internal server error.")
			}
		}()
		h.ServeHTTP(w, r)
	})
}
