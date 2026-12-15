package main

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"go/ast"
	"go/format"
	"go/parser"
	"go/token"
	"log/slog"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/authzed/spicedb/pkg/schemadsl/compiler"
	"github.com/authzed/spicedb/pkg/schemadsl/generator"
)

const packageName = "authzcontracts"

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

	temp, err := os.MkdirTemp(".", ".generate-")
	if err != nil {
		return err
	}
	defer func() {
		if err := os.RemoveAll(temp); err != nil {
			slog.WarnContext(ctx, "remove generation directory", "path", temp, "error", err)
		}
	}()

	schema := filepath.Join(temp, "schema.zed")
	if err := os.WriteFile(schema, []byte(compiled), 0o600); err != nil {
		return err
	}

	output := filepath.Join(temp, packageName)
	cmd := exec.CommandContext(ctx, "go", "tool", "authzed-codegen", "--output", output, schema)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	if err := cmd.Run(); err != nil {
		return fmt.Errorf("run authzed-codegen: %w", err)
	}

	return moveBindings(output, temp)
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

func moveBindings(output, staging string) error {
	files, err := filepath.Glob(filepath.Join(output, "*", "*.gen.go"))
	if err != nil {
		return err
	}

	files = append(files, filepath.Join(output, "schema.gen.go"))

	names := make([]string, 0, len(files))
	seen := make(map[string]bool, len(files))

	for _, path := range files {
		name := strings.TrimSuffix(filepath.Base(path), ".gen.go") + ".go"
		if seen[name] {
			return fmt.Errorf("duplicate generated filename %s", name)
		}

		seen[name] = true
		names = append(names, name)

		code, err := formatBinding(path)
		if err != nil {
			return err
		}

		if err := os.WriteFile(filepath.Join(staging, name), code, 0o644); err != nil {
			return err
		}
	}

	for _, name := range names {
		if err := os.Rename(filepath.Join(staging, name), name); err != nil {
			return err
		}
	}

	return nil
}

func formatBinding(path string) ([]byte, error) {
	positions := token.NewFileSet()

	file, err := parser.ParseFile(positions, path, nil, parser.ParseComments|parser.SkipObjectResolution)
	if err != nil {
		return nil, err
	}

	file.Name.Name = packageName

	// Keep the SpiceDB namespaces stable while exposing idiomatic Go names.
	names := strings.NewReplacer(
		"Projectrole", "ProjectRole",
		"Projectassignment", "ProjectAssignment",
	)
	ast.Inspect(file, func(node ast.Node) bool {
		switch n := node.(type) {
		case *ast.Ident:
			n.Name = names.Replace(n.Name)
		case *ast.Comment:
			n.Text = names.Replace(n.Text)
		}

		return true
	})

	var code bytes.Buffer
	if err := format.Node(&code, positions, file); err != nil {
		return nil, fmt.Errorf("format %s: %w", path, err)
	}

	return code.Bytes(), nil
}
