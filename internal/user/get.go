package user

import (
	"context"
	"debezium_client/pkg/api"
	"net/http"
)

func (s *server) GetUser(res http.ResponseWriter, req *http.Request) {
}

func (s *service) GetUser(ctx context.Context, req *api.GetUserRequest) (*api.User, error) {
	return s.repository.GetUser(ctx, req)
}

func (r *psRepository) GetUser(ctx context.Context, req *api.GetUserRequest) (*api.User, error) {
	return nil, nil
}
