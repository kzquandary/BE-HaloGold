// Package docs embeds the committed OpenAPI document and registers it with
// Swaggo so the HTTP router can serve an interactive Swagger UI.
package docs

import (
	_ "embed"

	"github.com/swaggo/swag"
)

// swaggerJSON contains the embedded OpenAPI JSON document.
//
//go:embed swagger.json
var swaggerJSON string

// document implements swag.Spec by returning the embedded OpenAPI document.
type document struct{}

// ReadDoc returns the complete embedded OpenAPI JSON string.
func (*document) ReadDoc() string { return swaggerJSON }

// init registers the embedded document under Swaggo's default instance name.
func init() { swag.Register("swagger", &document{}) }
