package schema

import (
	"embed"
	"fmt"
	"io/fs"
	"sort"
	"strings"
)

//go:embed schema.graphql query/*.graphql mutation/*.graphql
var schemaFS embed.FS

func Load() (string, error) {
	files := []string{
		"schema.graphql",
	}

	for _, dir := range []string{"query", "mutation"} {
		err := fs.WalkDir(schemaFS, dir, func(path string, d fs.DirEntry, err error) error {
			if err != nil {
				return err
			}

			if d.IsDir() {
				return nil
			}

			if strings.HasSuffix(path, ".graphql") {
				files = append(files, path)
			}

			return nil
		})
		if err != nil {
			return "", err
		}
	}

	sort.Strings(files[1:])

	var builder strings.Builder

	for _, file := range files {
		content, err := schemaFS.ReadFile(file)
		if err != nil {
			return "", fmt.Errorf("read graphql file %s: %w", file, err)
		}

		builder.WriteString("\n# ")
		builder.WriteString(file)
		builder.WriteString("\n")
		builder.Write(content)
		builder.WriteString("\n")
	}

	return builder.String(), nil
}
