APP_NAME  = backend-activities

GIT_TAG = $(shell git describe --tags `git rev-list --tags --max-count=1`)

run:
	go run main.go

build:
	go test ./...
	docker build -t samuelanjel/$(APP_NAME):$(GIT_TAG) . --platform=linux/arm64

push:
	docker push samuelanjel/$(APP_NAME):$(GIT_TAG)

bp: build push