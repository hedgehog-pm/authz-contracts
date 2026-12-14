.PHONY: generate fmt lint

generate:
	go tool generate

fmt:
	go tool golangci-lint fmt

lint:
	go tool golangci-lint config verify
	go tool golangci-lint run
