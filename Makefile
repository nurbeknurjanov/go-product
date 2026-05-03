DB_HOST_FROM_ENVIRONMENT := $(DB_HOST)
include .env

ifneq ($(strip $(DB_HOST_FROM_ENVIRONMENT)),)
	DB_CONNECT := $(subst $(DB_HOST),$(DB_HOST_FROM_ENVIRONMENT),$(DB_CONNECT))
endif

.PHONY: print
print:
	echo "DB_CONNECT = $(DB_CONNECT)"

.PHONY: build
build:
	go build -v -o exe_file ./cmd

.PHONY: up
up:
	go run -race ./cmd

.PHONY: test
test:
	#ENVFILE=/var/www/go/go-product/.env go test ./internal/use_cases/product/... -v -run TestGet
	ENVFILE=/var/www/go/go-product/.env go test ./internal/...
	#ENVFILE=/var/www/go/go-product/.env go test ./internal/controllers/... -count=1 -v -run TestGet/create
	#ENVFILE=/var/www/go/go-product/.env go test ./internal/controllers/... -count=1 -v -run ^TestGet/create$
	#-v показывает дебаги, -count=1 отключает кеш

.PHONY: migrate-up
migrate-up:
	migrate -path ./internal/migrations/postgres -database $(DB_CONNECT) up
#migrate -path ./internal/migrations/clickhouse -database "clickhouse://default:mysecretpassword@localhost:8124/default" up
#migrate create -ext json -dir ./internal/migrations/mongo create_categories
#migrate -path ./internal/migrations/mongo -database "mongodb://nurbek:123123@localhost:27018/cms?authSource=admin" up

.PHONY: migrate-down
migrate-down:
	migrate -path ./internal/migrations/postgres -database $(DB_CONNECT) down

.PHONY: swag
swag:
	swag init -g cmd/main.go --dir ./ --parseDependency --parseInternal
	#swag init -g routes.go --dir ./internal/controllers/http

.DEFAULT_GOAL := up

#go get -u github.com/nurbeknurjanov/go-product-proto@v0.1.1