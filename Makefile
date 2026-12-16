LDFLAGS = -ldflags "-s -w"

.PHONY: build
build:
	env CGO_ENABLED=0 go build ${LDFLAGS} -o watchdog ./

.PHONY: test
test:
	go test ./...

.PHONY: lint
lint:
	golangci-lint run
