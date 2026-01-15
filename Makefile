.PHONY:

PWD=$(shell pwd)
PASSPHRASE_PATH ?= ~/gpg-passphrase

indx:
	go run cmd/task/mongo_indx.go

run:
	go run cmd/api/main.go

swag:
	swag init -p snakecase -g cmd/api/main.go

test:
	go test --short -coverprofile=cover.out -v ./...
	make test.coverage

test.coverage:
	go tool cover -func=cover.out

test.pkg.cover:
	go test ./pkg/... -cover -v

encrypt:
	gpg --symmetric --passphrase-file $(PASSPHRASE_PATH) --batch --armor --yes --output chart/secret.yaml.gpg chart/templates/secret.yaml

decrypt:
	gpg --decrypt --batch --passphrase-file $(PASSPHRASE_PATH) --yes --output chart/templates/secret.yaml chart/secret.yaml.gpg

lint:
	go mod tidy
	go fmt ./...
	go vet ./...
	go get golang.org/x/lint/golint
	golint -set_exit_status $(go list ./...)
	go get github.com/golangci/golangci-lint/cmd/golangci-lint
	golangci-lint run -E gofmt -E golint -E vet