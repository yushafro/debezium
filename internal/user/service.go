package user

import (
	"debezium_client/pkg/api"
)

type service struct {
	api.UserServiceServer

	repository repository
}

func NewService(repo repository) *service {
	return &service{
		repository: repo,
	}
}
