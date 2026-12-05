package mcp

import (
	"context"

	sdk "github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/nodelogicau/particulars-cli/internal/view"
)

type statusIn struct {
	Detail bool `json:"detail,omitempty" jsonschema:"return the full conflict reports (every unsynthesised and stale id) and uncommitted paths instead of counts"`
}

func (s *Server) workspaceStatus(ctx context.Context, req *sdk.CallToolRequest, in statusIn) (*sdk.CallToolResult, any, error) {
	return viewResult(view.Status(ctx, s.ws, in.Detail))
}
