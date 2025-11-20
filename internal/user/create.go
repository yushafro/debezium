package user

import (
	"context"
	"debezium_client/pkg/api"
	"net/http"
)

func (s *server) CreateUser(res http.ResponseWriter, req *http.Request) {
}

func (s *service) CreateUser(ctx context.Context, req *api.CreateUserRequest) (*api.User, error) {
	return s.repository.CreateUser(ctx, req)
}

func (r *psRepository) CreateUser(
	ctx context.Context,
	req *api.CreateUserRequest,
) (*api.User, error) {
	return nil, nil
}
