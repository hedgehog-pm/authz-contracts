.PHONY: generate fmt lint

generate:
	go tool generate
	rm -f project.go projectassignment.go projectrole.go schema.go system.go user.go workspace.go

fmt:
	go tool golangci-lint fmt

lint:
	go tool golangci-lint config verify
	go tool golangci-lint run
