package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"os"
	"os/exec"
	"strings"

	"github.com/authzed/spicedb/pkg/schemadsl/compiler"
	"github.com/authzed/spicedb/pkg/schemadsl/generator"
)

func main() {
	ctx := context.Background()
	if err := generate(ctx); err != nil {
		slog.ErrorContext(ctx, "generate bindings", "error", err)
		os.Exit(1)
	}
}

func generate(ctx context.Context) error {
	compiled, err := compileSchema(ctx)
	if err != nil {
		return err
	}

	cmd := exec.CommandContext(ctx, "go", "tool", "spicedb-gen",
		"--schema", "-", "--lang", "go", "--out", "permissions.go",
		"--go.package=authzcontracts",
		"--go.rename=user/user=User,role/projectrole=ProjectRole,role/projectassignment=ProjectAssignment,system/system=System,workspace/workspace=Workspace,project/project=Project",
	)
	cmd.Stdin = strings.NewReader(compiled)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	if err := cmd.Run(); err != nil {
		return fmt.Errorf("run spicedb-gen: %w", err)
	}

	return nil
}

func compileSchema(ctx context.Context) (string, error) {
	const entry = "schema/schema.zed"

	source, err := os.ReadFile(entry)
	if err != nil {
		return "", err
	}

	schema, err := compiler.Compile(compiler.InputSchema{
		Source:       entry,
		SchemaString: string(source),
	}, compiler.RequirePrefixedObjectType(), compiler.SourceFolder("schema"))
	if err != nil {
		return "", fmt.Errorf("compile %s: %w", entry, err)
	}

	text, ok, err := generator.GenerateSchema(ctx, schema.OrderedDefinitions)
	if err != nil {
		return "", fmt.Errorf("render compiled schema: %w", err)
	}

	if !ok {
		return "", errors.New("compiled schema contains unsupported definitions")
	}

	return text + "\n", nil
}
