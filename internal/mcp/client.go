package mcp

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

const defaultMCPEndpoint = "http://127.0.0.1:8008/mcp"

type Client struct {
	session *mcp.ClientSession
}

type ToolResult struct {
	Content string
	IsError bool
}

func (r ToolResult) ModelContent() string {
	if !r.IsError {
		return r.Content
	}

	result, err := json.Marshal(struct {
		IsError bool   `json:"isError"`
		Content string `json:"content"`
	}{IsError: true, Content: r.Content})
	if err != nil {
		return `{"isError":true}`
	}
	return string(result)
}

func NewClient(ctx context.Context) (*Client, error) {
	client := mcp.NewClient(&mcp.Implementation{
		Name:    "rachel-backend",
		Version: "1.0.0",
	}, nil)

	session, err := client.Connect(ctx, &mcp.StreamableClientTransport{
		Endpoint: defaultMCPEndpoint,
	}, nil)
	if err != nil {
		return nil, fmt.Errorf("mcp connect failed: %w", err)
	}

	return &Client{session: session}, nil
}

func (c *Client) Close() error {
	if c.session != nil {
		return c.session.Close()
	}
	return nil
}

func (c *Client) ListTools(ctx context.Context) ([]*mcp.Tool, error) {
	result, err := c.session.ListTools(ctx, nil)

	if err != nil {
		return nil, fmt.Errorf("list tools failed: %w", err)
	}

	return result.Tools, nil
}

func (c *Client) CallTool(ctx context.Context, name string, arguments map[string]any) (ToolResult, error) {
	result, err := c.session.CallTool(ctx, &mcp.CallToolParams{
		Name:      name,
		Arguments: arguments,
	})

	if err != nil {
		return ToolResult{}, fmt.Errorf("call tool %q failed: %w", name, err)
	}

	return serializeToolResult(result), nil
}

func serializeToolResult(result *mcp.CallToolResult) ToolResult {
	if result == nil {
		return ToolResult{Content: `{"success":false,"error":"empty result"}`, IsError: true}
	}

	if result.StructuredContent != nil {
		b, err := json.Marshal(result.StructuredContent)
		if err == nil {
			return ToolResult{Content: string(b), IsError: result.IsError}
		}
	}

	var parts []string
	for _, content := range result.Content {
		if tc, ok := content.(*mcp.TextContent); ok && tc.Text != "" {
			parts = append(parts, tc.Text)
		}
	}

	if len(parts) > 0 {
		return ToolResult{Content: strings.Join(parts, "\n"), IsError: result.IsError}
	}

	if result.IsError {
		return ToolResult{Content: `{"success":false,"error":"tool returned error"}`, IsError: true}
	}

	return ToolResult{Content: `{"success":true}`}
}
