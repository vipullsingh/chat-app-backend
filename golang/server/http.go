package server

import (
	"context"
	"net/http"

	serverconfig "chatapp/config/serverConfig"
	"chatapp/lib/logger"
	"chatapp/server/middleware"
)

type WebServer struct {
	Port string `required:"true" split_words:"true"`
}

type Http struct {
	HttpServer      *http.Server
	webServerConfig WebServer
	ctx             context.Context
}

func NewHttp(ctx context.Context) *Http {
	webConfig := WebServer{Port: serverconfig.API_PORT}
	return &Http{&http.Server{}, webConfig, ctx}
}

func (h *Http) Initialize() error {
	h.HttpServer.Handler = middleware.HandleCors(NewRouter().Initialize())
	h.HttpServer.Addr = ":" + h.webServerConfig.Port
	return nil
}

func (h *Http) Run() error {

	logger.Info(h.ctx, "HTTP server started listening at port "+h.webServerConfig.Port+"...")
	if err := h.HttpServer.ListenAndServe(); err != nil {
		logger.Info(h.ctx, "failed to start HTTP service.")
		return err
	}
	//
	// we are using caddle for tls connection so running the go server in http
	//
	// siteCRT := serverconfig.CERT_NAME //os.Getenv("CERT_NAME")
	// siteKEY := serverconfig.KEY_NAME
	// if err := h.HttpServer.ListenAndServeTLS(siteCRT, siteKEY); err != nil {
	// 	logger.Info("failed to start HTTP service.")
	// 	return err
	// }
	return nil
}

func (h *Http) Shutdown() error {
	return h.HttpServer.Close()
}
