package middleware

import (
	"chatapp/lib/logger"
	"context"
	"net/http"
	"net/url"
	"strings"
)

// Middleware to handle cors and preflight

func HandleCors(h http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		origin := r.Header.Get("Origin")
		if !isOriginAllowed(r.Context(), origin, w) {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}
		if r.Method == http.MethodOptions && r.Header.Get("Access-Control-Request-Method") != "" {
			w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")
			w.WriteHeader(http.StatusNoContent)

		} else {
			h.ServeHTTP(w, r)
		}
	})
}

// check if origin is allowed
func isOriginAllowed(ctx context.Context, origin string, w http.ResponseWriter) bool {
	parsedUrl, err := url.Parse(origin)
	logger.Info(ctx, "origin : "+origin)
	if err == nil {
		host := parsedUrl.Host
		logger.Info(ctx, "host : "+host)
		if host != "" {
			if strings.Contains(host, "localhost") {
				w.Header().Set("Access-Control-Allow-Origin", origin)
				return true
			}
			needle := "vibify.com"
			domain := host[len(host)-len(needle):]
			if domain == needle {
				w.Header().Set("Access-Control-Allow-Origin", origin)
				return true
			}
		} else {
			logger.Info(ctx, "Origin is empty")
			return true
		}
		logger.Info(ctx, "Not valid domain : "+host)
	}
	return false
}
