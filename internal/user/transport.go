package user

import (
	"context"
	"debezium_client/internal/config"
	"net/http"
)

type server struct {
	srv     *http.Server
	service *service
}

func NewServer(cfg *config.Config, service *service) *server {
	mux := http.NewServeMux()

	srv := &server{
		srv: &http.Server{
			Addr:    cfg.Host + ":" + cfg.Port,
			Handler: mux,
		},
		service: service,
	}

	mux.HandleFunc("/", srv.CreateUser)

	return srv
}

func (s *server) Start() error {
	return s.srv.ListenAndServe()
}

func (s *server) Stop(ctx context.Context) error {
	return s.srv.Shutdown(ctx)
}
