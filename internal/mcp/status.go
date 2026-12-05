package mcp

import (
	"context"

	sdk "github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/nodelogicau/particulars-cli/internal/view"
)

type statusIn struct{}

func (s *Server) workspaceStatus(ctx context.Context, req *sdk.CallToolRequest, _ statusIn) (*sdk.CallToolResult, any, error) {
	return viewResult(view.Status(ctx, s.ws))
}
