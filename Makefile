APP_NAME  = backend-activities

GIT_TAG = $(shell git describe --tags `git rev-list --tags --max-count=1`)

run:
	go run main.go

build:
	go test ./...
	docker buildx build -o type=docker --platform=linux/arm64 -t samuelanjel/$(APP_NAME):$(GIT_TAG) .

push:
	docker push samuelanjel/$(APP_NAME):$(GIT_TAG)

bp: build push