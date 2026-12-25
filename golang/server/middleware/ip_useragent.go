package middleware

import (
	ipUtils "chatapp/lib/ip"
	user_agent "chatapp/lib/useragent"
	"context"
	"net/http"
)

// var ipCache sync.Map // In-memory cache for IP lookups

// Middleware to fetch IP info and User-Agent details
func IPUserAgentMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ip := ipUtils.GetIP(r)

		// Skip lookup if it's a private/internal IP
		if ipUtils.IsPrivateIP(ip) {
			// logger.Println("Skipping lookup for private/internal IP:", ip)
		}

		// TODO::  implement check and get value from cache
		ipInfo, err := ipUtils.GetIPInfo(ip)
		if err != nil {
			// log.Println("Error fetching IP info:", err)
		}
		//else store in cache

		// Store in context
		ctx := context.WithValue(r.Context(), "ip", ipInfo)

		// useragent
		deviceInfo := user_agent.GetDeviceInfo(r.UserAgent())
		ctx = context.WithValue(ctx, "device", deviceInfo)

		// Call next handler with updated context
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}
