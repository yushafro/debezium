# Docker
docker-build:
	docker compose --env-file config/postgres.env up --build -d
docker-up:
	docker compose --env-file config/postgres.env up -d 
docker-down:
	docker compose down

# build
build-debezium:
	go build -o debezium cmd/debezium/*.go
proto:
	protoc --go_out=. --go-grpc_out=. api/user.proto

# run
local:
	go run cmd/debezium/*.go -env-file="config/local.env" -env-file="config/postgres-local.env"
lint:
	golangci-lint run --fix