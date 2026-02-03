package bootstrap

import (
	"net/http"

	"api-gateway-platform/internal/config"
)

// NewHTTPServer：统一 http.Server（timeouts）

func NewHTTPServer(c config.ServerConfig, h http.Handler) *http.Server {
	return &http.Server{
		Addr:              c.Addr,
		Handler:           h,
		ReadHeaderTimeout: c.ReadHeaderTimeout(),
		ReadTimeout:       c.ReadTimeout(),
		WriteTimeout:      c.WriteTimeout(),
		IdleTimeout:       c.IdleTimeout(),
	}
}
