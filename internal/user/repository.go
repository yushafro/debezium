package user

import (
	"debezium_client/pkg/api"

	"github.com/Masterminds/squirrel"
	"github.com/jackc/pgx/v5/pgxpool"
)

type repository interface {
	api.UserServiceServer
}

type psRepository struct {
	api.UnimplementedUserServiceServer

	db      *pgxpool.Pool
	builder squirrel.StatementBuilderType
}

func NewPGRepository(db *pgxpool.Pool) repository {
	return &psRepository{
		db:      db,
		builder: squirrel.StatementBuilder.PlaceholderFormat(squirrel.Dollar),
	}
}
