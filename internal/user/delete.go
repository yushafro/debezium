package user

import (
	"context"
	"debezium_client/pkg/api"

	"google.golang.org/protobuf/types/known/emptypb"
)

func (s *service) DeleteUser(
	ctx context.Context,
	req *api.DeleteUserRequest,
) (*emptypb.Empty, error) {
	return s.repository.DeleteUser(ctx, req)
}

func (r *psRepository) DeleteUser(
	ctx context.Context,
	req *api.DeleteUserRequest,
) (*emptypb.Empty, error) {
	return nil, nil
}
