.DEFAULT_GOAL := help

GOPRIVATE=gitlab.mk-dev.ru
PROJECT_NAME ?= $(notdir $(CURDIR))
FROM_IMAGE_TAG=1.23.0-alpine
RESULT_IMAGE_TAG=3.19.3
BINARY_NAME=cpg-service

UNAME_S := $(shell uname -s)
SWAGGER_BINARY_NAME=cpg-swagger

ifeq ($(UNAME_S),Linux)
GOOS+=linux
endif

ifeq ($(UNAME_S),Darwin)
GOOS+=darwin
endif

ifneq (,$(wildcard ./.env))
    include .env
    export
endif

init:	## Initialize project, download dependecies
	GOPRIVATE=${GOPRIVATE} go mod tidy
	GOPRIVATE=${GOPRIVATE} go mod vendor

binary: build build-swagger

build:	## Build app
	GOLANG_PROTOBUF_REGISTRATION_CONFLICT=ignore CGO_ENABLED=0 GOOS=${GOOS} GOARCH=${GOARCH} GOPRIVATE=${GOPRIVATE} go build -o ./bin/${BINARY_NAME} ./cmd/server

build-swagger:
	GOLANG_PROTOBUF_REGISTRATION_CONFLICT=ignore CGO_ENABLED=0 GOOS=${GOOS} GOARCH=${GOARCH} GOPRIVATE=${GOPRIVATE} go build -o ./bin/${SWAGGER_BINARY_NAME} ./cmd/${BINARY_NAME}-server

lint: ## Lint app
	golangci-lint run --timeout=10m ./internal/... ./cmd/...


docker-build: init	## Build docker image
	docker buildx build \
	--no-cache \
	--build-arg FROM_IMAGE_TAG=${FROM_IMAGE_TAG} \
	--build-arg RESULT_IMAGE_TAG=${RESULT_IMAGE_TAG} \
	--build-arg BINARY_NAME=${BINARY_NAME} \
	-t ${IMAGE_NAME}:${GIT_BRANCH} -f .docker/app/Dockerfile ./

run:
	GOLANG_PROTOBUF_REGISTRATION_CONFLICT=ignore CGO_ENABLED=0 GOOS=${GOOS} GOARCH=${GOARCH} GOPRIVATE=${GOPRIVATE} go run ./cmd/server/*.go

run-swagger:
	GOLANG_PROTOBUF_REGISTRATION_CONFLICT=ignore CGO_ENABLED=0 GOOS=${GOOS} GOARCH=${GOARCH} GOPRIVATE=${GOPRIVATE} go run ./cmd/${SWAGGER_BINARY_NAME}-server/*.go --tls-certificate=./bin/crt.crt --tls-key=./bin/key.key

help:	## displays this help page
	@grep -E '^[a-zA-Z_-]+:.*?## .*$$' $(MAKEFILE_LIST) | sort | awk 'BEGIN {FS = ":.*?## "}; {printf "\033[36m%-30s\033[0m %s\n", $$1, $$2}'
