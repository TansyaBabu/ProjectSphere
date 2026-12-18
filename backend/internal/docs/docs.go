// Package docs serves the OpenAPI description and Swagger UI from the binary.
package docs

import (
	"embed"
	"io/fs"
	"net/http"
)

//go:embed ui
var files embed.FS

// FS returns the documentation site.
func FS() http.FileSystem {
	sub, err := fs.Sub(files, "ui")
	if err != nil {
		panic(err) // the directory is embedded at build time
	}
	return http.FS(sub)
}

// OpenAPI returns the API description.
func OpenAPI() ([]byte, error) { return files.ReadFile("ui/openapi.yaml") }
