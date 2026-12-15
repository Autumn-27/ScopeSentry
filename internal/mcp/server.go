package mcp

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/Autumn-27/ScopeSentry/internal/constants"
	"github.com/Autumn-27/ScopeSentry/internal/logger"
	"github.com/modelcontextprotocol/go-sdk/mcp"
	"go.uber.org/zap"
)

func newServer() *mcp.Server {
	server := mcp.NewServer(&mcp.Implementation{
		Name:    "scopesentry",
		Version: constants.Version,
	}, nil)

	registerTools(server)
	return server
}

// safeTool 为工具处理函数加上 panic 兜底：go-sdk 在独立 goroutine 中执行工具，
// 未捕获的 panic 会直接终止整个 ScopeSentry 进程，而不是返回一次工具调用错误。
func safeTool[I any](fn func(context.Context, *mcp.CallToolRequest, I) (*mcp.CallToolResult, any, error)) func(context.Context, *mcp.CallToolRequest, I) (*mcp.CallToolResult, any, error) {
	return func(ctx context.Context, req *mcp.CallToolRequest, input I) (res *mcp.CallToolResult, extra any, err error) {
		defer func() {
			if r := recover(); r != nil {
				logger.Error("mcp tool panic recovered", zap.Any("panic", r), zap.Stack("stack"))
				res, extra, err = errorResult("工具执行失败（内部错误）", fmt.Errorf("%v", r))
			}
		}()
		return fn(ctx, req, input)
	}
}

func jsonToolResult(v any) (*mcp.CallToolResult, any, error) {
	data, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return nil, nil, err
	}
	return &mcp.CallToolResult{
		Content: []mcp.Content{&mcp.TextContent{Text: string(data)}},
	}, nil, nil
}

func errorResult(msg string, err error) (*mcp.CallToolResult, any, error) {
	text := msg
	if err != nil {
		text = fmt.Sprintf("%s: %v", msg, err)
	}
	return &mcp.CallToolResult{
		IsError: true,
		Content: []mcp.Content{&mcp.TextContent{Text: text}},
	}, nil, nil
}
