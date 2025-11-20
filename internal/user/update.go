package user

import (
	"context"
	"debezium_client/pkg/api"
)

func (s *service) UpdateUser(ctx context.Context, req *api.UpdateUserRequest) (*api.User, error) {
	return s.repository.UpdateUser(ctx, req)
}

func (r *psRepository) UpdateUser(
	ctx context.Context,
	req *api.UpdateUserRequest,
) (*api.User, error) {
	return nil, nil
}
