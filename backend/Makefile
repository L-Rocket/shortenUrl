APP_NAME=api
MOCK_APP_NAME=mockapi

.PHONY: run mock tidy fmt test build

run:
	go run ./cmd/$(APP_NAME)

mock:
	go run ./cmd/$(MOCK_APP_NAME)

tidy:
	go mod tidy

fmt:
	go fmt ./...

test:
	go test ./...

build:
	mkdir -p bin && go build -o bin/$(APP_NAME) ./cmd/$(APP_NAME)
