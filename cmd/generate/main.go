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
	compiled, err := compileSchema()
	if err != nil {
		return err
	}

	text, ok, err := generator.GenerateSchema(ctx, compiled.OrderedDefinitions)
	if err != nil {
		return fmt.Errorf("render compiled schema: %w", err)
	}

	if !ok {
		return errors.New("compiled schema contains unsupported definitions")
	}

	args := []string{
		"tool", "spicedb-gen",
		"--schema", "-", "--lang", "go", "--out", "permissions.go",
		"--go.package=authzcontracts",
	}
	if renames := namespaceRenames(compiled); len(renames) > 0 {
		args = append(args, "--go.rename="+strings.Join(renames, ","))
	}

	cmd := exec.CommandContext(ctx, "go", args...)
	cmd.Stdin = strings.NewReader(text + "\n")
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	if err := cmd.Run(); err != nil {
		return fmt.Errorf("run spicedb-gen: %w", err)
	}

	return nil
}

func compileSchema() (*compiler.CompiledSchema, error) {
	const entry = "schema/schema.zed"

	source, err := os.ReadFile(entry)
	if err != nil {
		return nil, err
	}

	schema, err := compiler.Compile(compiler.InputSchema{
		Source:       entry,
		SchemaString: string(source),
	}, compiler.RequirePrefixedObjectType(), compiler.SourceFolder("schema"))
	if err != nil {
		return nil, fmt.Errorf("compile %s: %w", entry, err)
	}

	return schema, nil
}

func namespaceRenames(schema *compiler.CompiledSchema) []string {
	var renames []string

	for _, definition := range schema.ObjectDefinitions {
		name := definition.GetName()
		if !strings.Contains(name, "/") {
			continue
		}

		var identifier strings.Builder
		for _, part := range strings.FieldsFunc(name, func(r rune) bool {
			return r == '/' || r == '_'
		}) {
			identifier.WriteString(strings.ToUpper(part[:1]))
			identifier.WriteString(part[1:])
		}

		renames = append(renames, name+"="+identifier.String())
	}

	return renames
}
