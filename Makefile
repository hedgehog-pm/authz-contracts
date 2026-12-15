.PHONY: generate generate-prototype fmt lint

generate:
	go tool generate

fmt:
	go tool golangci-lint fmt

lint:
	go tool golangci-lint config verify
	go tool golangci-lint run

# Build spicedb-gen from the pinned upstream checkout used in CI first.
# Keep prototype output outside the existing package until migration is ready.
generate-prototype:
	@set -e; schema=$$(mktemp); trap 'rm -f "$$schema"' EXIT; \
		go tool generate -schema-only > "$$schema"; \
		"$${SPICEDB_GEN:-spicedb-gen}" --schema "$$schema" --lang go \
			--go.package=authzcontracts \
			--go.rename=user/user=User,role/projectrole=ProjectRole,role/projectassignment=ProjectAssignment,system/system=System,workspace/workspace=Workspace,project/project=Project \
			--out "$${PROTOTYPE_OUTPUT:-.prototype/permissions.gen.go}"
