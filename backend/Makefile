.PHONY: fmt lint test tidy

fmt:
	gofmt -w ./...

lint:
	golangci-lint run ./...

test:
	go test ./...

tidy:
	go mod tidy
