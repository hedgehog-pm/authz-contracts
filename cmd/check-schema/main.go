package main

import (
	"context"
	"fmt"
	"log/slog"
	"os"
	"path/filepath"
	"slices"
	"strings"

	caveattypes "github.com/authzed/spicedb/pkg/caveats/types"
	"github.com/authzed/spicedb/pkg/diff"
	"github.com/authzed/spicedb/pkg/diff/caveats"
	"github.com/authzed/spicedb/pkg/diff/namespace"
	"github.com/authzed/spicedb/pkg/schema"
	"github.com/authzed/spicedb/pkg/schemadsl/compiler"
	"github.com/authzed/spicedb/pkg/schemadsl/input"
)

func main() {
	ctx := context.Background()

	if len(os.Args) != 3 {
		slog.ErrorContext(ctx, "usage: go tool check-schema <base.zed> <current.zed>")
		os.Exit(1)
	}

	if err := checkSchema(ctx, os.Args[1], os.Args[2]); err != nil {
		slog.ErrorContext(ctx, "check schema", "error", err)
		os.Exit(1)
	}

	fmt.Println("Schema changes are additive")
}

func checkSchema(ctx context.Context, basePath, currentPath string) error {
	base, err := readSchema(ctx, basePath)
	if err != nil {
		return err
	}

	current, err := readSchema(ctx, currentPath)
	if err != nil {
		return err
	}

	changes, err := diff.DiffSchemas(base, current, caveattypes.Default.TypeSet)
	if err != nil {
		return fmt.Errorf("compare schemas: %w", err)
	}

	var violations []string
	for _, name := range changes.RemovedNamespaces {
		violations = append(violations, "removed definition "+name)
	}

	for _, name := range changes.RemovedCaveats {
		violations = append(violations, "removed caveat "+name)
	}

	allowedChanges := []namespace.DeltaType{
		namespace.AddedRelation,
		namespace.AddedPermission,
		namespace.NamespaceCommentsChanged,
		namespace.ChangedRelationComment,
		namespace.ChangedPermissionComment,
	}

	for name, definition := range changes.ChangedNamespaces {
		for _, change := range definition.Deltas() {
			if slices.Contains(allowedChanges, change.Type) {
				continue
			}

			violations = append(violations, fmt.Sprintf("%s#%s: %s", name, change.RelationName, change.Type))
		}
	}

	for name, caveat := range changes.ChangedCaveats {
		for _, change := range caveat.Deltas() {
			if change.Type != caveats.CaveatCommentsChanged {
				violations = append(violations, fmt.Sprintf("caveat %s: %s", name, change.Type))
			}
		}
	}

	if len(violations) > 0 {
		slices.Sort(violations)
		return fmt.Errorf("schema changes must be additive:\n%s", strings.Join(violations, "\n"))
	}

	return nil
}

func readSchema(ctx context.Context, path string) (diff.DiffableSchema, error) {
	source, err := os.ReadFile(path)
	if err != nil {
		return diff.DiffableSchema{}, err
	}

	compiled, err := compiler.Compile(compiler.InputSchema{
		Source:       input.Source(filepath.Base(path)),
		SchemaString: string(source),
	}, compiler.RequirePrefixedObjectType(), compiler.SourceFolder(filepath.Dir(path)))
	if err != nil {
		return diff.DiffableSchema{}, fmt.Errorf("compile %s: %w", path, err)
	}

	typeSystem := schema.NewTypeSystem(schema.ResolverForSchema(compiled))
	for _, definition := range compiled.ObjectDefinitions {
		if _, err := typeSystem.GetValidatedDefinition(ctx, definition.Name); err != nil {
			return diff.DiffableSchema{}, fmt.Errorf("validate %s: %w", path, err)
		}
	}

	return diff.NewDiffableSchemaFromCompiledSchema(compiled), nil
}
