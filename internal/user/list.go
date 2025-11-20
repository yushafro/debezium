package user

import (
	"context"
	"debezium_client/pkg/api"
	"debezium_client/pkg/httputil"
	"encoding/json"
	"net/http"
)

func (s *server) ListUsers(res http.ResponseWriter, req *http.Request) {
	offset := 0
	limit := 10

	users, err := s.service.ListUsers(req.Context(), &api.ListUsersRequest{
		Offset: int64(offset),
		Limit:  int64(limit),
	})
	if err != nil {
		http.Error(res, err.Error(), http.StatusInternalServerError)

		return
	}

	bytes, err := json.Marshal(users)
	if err != nil {
		http.Error(res, err.Error(), http.StatusInternalServerError)
	}

	res.Header().Set(httputil.ContentType, httputil.JSON)
	res.Write(bytes)
}

func (s *service) ListUsers(
	ctx context.Context,
	req *api.ListUsersRequest,
) (*api.ListUsersResponse, error) {
	return s.repository.ListUsers(ctx, req)
}

func (r *psRepository) ListUsers(
	ctx context.Context,
	req *api.ListUsersRequest,
) (*api.ListUsersResponse, error) {
	query, args, err := r.builder.Select("id", "").
		From("users").
		Limit(uint64(req.GetLimit())).
		Offset(uint64(req.GetOffset())).
		ToSql()
	if err != nil {
		return nil, err
	}

	rows, err := r.db.Query(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var users []*api.User
	for rows.Next() {
		user := new(api.User)

		err := rows.Scan(user.GetId())
		if err != nil {
			return nil, err
		}

		users = append(users, user)
	}

	if err = rows.Err(); err != nil {
		return nil, err
	}

	return &api.ListUsersResponse{
		Users: users,
	}, nil
}
