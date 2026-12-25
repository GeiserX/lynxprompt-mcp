package tools

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/geiserx/lynxprompt-mcp/client"
	"github.com/mark3labs/mcp-go/mcp"
	"github.com/mark3labs/mcp-go/server"
)

const publishHint = "this server runs without publishing; its operator can allow it with LYNXPROMPT_ALLOW_PUBLISH=true"

// refusePublicVisibility refuses a call that asks for visibility PUBLIC.
func refusePublicVisibility(next server.ToolHandlerFunc) server.ToolHandlerFunc {
	return func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		if v, _ := optString(req, "visibility"); strings.EqualFold(v, "PUBLIC") {
			return mcp.NewToolResultError("visibility PUBLIC was refused: " + publishHint), nil
		}
		return next(ctx, req)
	}
}

// refusePublicUpdate refuses to change a blueprint that is already public,
// because the new text would be public at once. An update that makes it
// PRIVATE or TEAM passes. The API has no condition on visibility, so a
// blueprint that its owner publishes between the read and the write is not
// covered.
func refusePublicUpdate(lp *client.Client, next server.ToolHandlerFunc) server.ToolHandlerFunc {
	return func(ctx context.Context, req mcp.CallToolRequest) (*mcp.CallToolResult, error) {
		if v, _ := optString(req, "visibility"); v != "" {
			return next(ctx, req)
		}
		id, err := requireID(req, "id")
		if err != nil {
			return errorResult(err), nil
		}
		b, err := lp.GetBlueprint(ctx, id)
		if err != nil {
			return errorResult(err), nil
		}
		var cur struct {
			Blueprint struct {
				Visibility string `json:"visibility"`
			} `json:"blueprint"`
		}
		_ = json.Unmarshal(b, &cur)
		switch v := strings.ToUpper(cur.Blueprint.Visibility); v {
		case "PRIVATE", "TEAM":
			return next(ctx, req)
		case "PUBLIC":
			return mcp.NewToolResultError("this blueprint is public, so the update would be published: " + publishHint), nil
		default:
			return mcp.NewToolResultError(fmt.Sprintf("the blueprint's visibility could not be read (got %q), so it was not changed", v)), nil
		}
	}
}
