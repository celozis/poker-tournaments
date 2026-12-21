.PHONY: test cov build generate

test:
	go test -count=1 ./...

cov:
	go test -cover ./...

build:
	go build ./cmd/...

generate:
	buf build
	buf generate
	go mod tidy