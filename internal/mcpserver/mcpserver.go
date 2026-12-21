// Package mcpserver expõe o hub por MCP (Model Context Protocol).
package mcpserver

import (
	"net/http"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// Instructions orienta o agente sobre como usar o hub.
const Instructions = "Professional Hub: guarda vagas, empresas e candidaturas do usuário. " +
	"Nunca invente informação de currículo; pergunte ao usuário o que faltar."

// New cria o servidor MCP e devolve o handler HTTP (transporte streamable).
func New(version string) http.Handler {
	s := mcp.NewServer(&mcp.Implementation{Name: "professional-hub", Version: version},
		&mcp.ServerOptions{Instructions: Instructions})
	return mcp.NewStreamableHTTPHandler(func(*http.Request) *mcp.Server { return s }, nil)
}
