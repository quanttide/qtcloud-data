// Package tools 把 provider 的九条 HTTP 路由一一映射成 MCP 工具，
// 不新增语义（工具名、参数、返回与 SKILL.md「工具总览」一致）。
//
// 两条边界：
//   - 鉴权不在这层：请求已过 gateway 中间件，这里只从 ctx 取身份；
//   - 代表权在这层：run_blueprint 的 customer_id 必须过授权表，拒绝裸信请求体。
//
// provider 本身九条路由无鉴权（业务在前置层把关），转发时不带 Authorization。
package tools

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"strings"

	"github.com/google/jsonschema-go/jsonschema"
	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/quanttide/qtcloud-mcp-server/internal/gateway"
	"github.com/quanttide/qtcloud-mcp-server/internal/grants"
)

// Server 持有转发与授权所需配置。
type Server struct {
	// BaseURL 是 provider 基址（如 http://localhost:8080 或网关内网地址）。
	BaseURL string
	// Grants 是 sub → 客户代表权表；空表 = 全部拒绝（fail-closed）。
	Grants grants.Table
	// HTTP 是转发用客户端；nil 用 http.DefaultClient。
	HTTP *http.Client
	// Logf 是审计出口；nil 用 log.Printf。每条工具调用记一行：谁、做了什么、结果。
	Logf func(format string, args ...any)
}

func (s *Server) httpClient() *http.Client {
	if s.HTTP != nil {
		return s.HTTP
	}
	return http.DefaultClient
}

func (s *Server) auditf(format string, args ...any) {
	if s.Logf != nil {
		s.Logf(format, args...)
		return
	}
	log.Printf(format, args...)
}

// Register 把九个工具挂到 MCP server 上。
func (s *Server) Register(srv *mcp.Server) {
	mcp.AddTool(srv, &mcp.Tool{
		Name:        "list_providers",
		Description: "列出可用的文件收发通道（dropbox、s3 等）",
		InputSchema: &jsonschema.Schema{Type: "object"},
	}, s.listProviders)

	mcp.AddTool(srv, &mcp.Tool{
		Name:        "list_blueprints",
		Description: "列出全部数据处理蓝图摘要：name、description、contract_summary、pipeline、rules_count",
		InputSchema: &jsonschema.Schema{Type: "object"},
	}, s.listBlueprints)

	mcp.AddTool(srv, &mcp.Tool{
		Name:        "get_blueprint",
		Description: "查看单个蓝图详情：完整 contract、pipeline.states / pipeline.steps",
		InputSchema: &jsonschema.Schema{Type: "object"},
	}, s.getBlueprint)

	mcp.AddTool(srv, &mcp.Tool{
		Name:        "run_blueprint",
		Description: "按蓝图执行一次流水线（服务端真的执行命令并写工作目录，执行前应与用户复述确认）。customer_id 必须在授权表内，否则 403",
		InputSchema: &jsonschema.Schema{Type: "object"},
	}, s.runBlueprint)

	mcp.AddTool(srv, &mcp.Tool{
		Name:        "send_file",
		Description: "发送文件到远端，返回 url",
		InputSchema: &jsonschema.Schema{Type: "object"},
	}, s.sendFile)

	mcp.AddTool(srv, &mcp.Tool{
		Name:        "receive_file",
		Description: "从远端 URL 接收文件到服务端本地路径",
		InputSchema: &jsonschema.Schema{Type: "object"},
	}, s.receiveFile)

	mcp.AddTool(srv, &mcp.Tool{
		Name:        "list_jobs",
		Description: "列出历史处理作业",
		InputSchema: &jsonschema.Schema{Type: "object"},
	}, s.listJobs)

	mcp.AddTool(srv, &mcp.Tool{
		Name:        "get_job",
		Description: "查看单条作业详情（status 为 success 才代表产出可用）",
		InputSchema: &jsonschema.Schema{Type: "object"},
	}, s.getJob)

	mcp.AddTool(srv, &mcp.Tool{
		Name:        "get_version",
		Description: "服务版本信息",
		InputSchema: &jsonschema.Schema{Type: "object"},
	}, s.getVersion)
}

// ── 输入结构（jsonschema 由结构体生成，json 名与 provider 字段一致） ──

type nameInput struct {
	Name string `json:"name" jsonschema:"蓝图名，来自 list_blueprints 的 name"`
}

type runInput struct {
	Blueprint  string `json:"blueprint" jsonschema:"蓝图名，来自 list_blueprints 的 name"`
	CustomerID string `json:"customer_id" jsonschema:"客户编号；令牌 sub 必须在授权表内可代表它，否则 403"`
	InputPath  string `json:"input_path" jsonschema:"服务端输入文件路径，必须在 PIPELINE_INPUT_DIR 之下"`
	WorkDir    string `json:"work_dir" jsonschema:"可选；不传时由服务端按作业 ID 生成"`
}

type sendInput struct {
	Provider   string `json:"provider" jsonschema:"收发通道名，来自 list_providers"`
	LocalPath  string `json:"local_path" jsonschema:"服务端本地文件路径"`
	RemotePath string `json:"remote_path" jsonschema:"远端目标路径"`
}

type receiveInput struct {
	Provider  string `json:"provider" jsonschema:"收发通道名，来自 list_providers"`
	URL       string `json:"url" jsonschema:"远端文件 URL"`
	LocalPath string `json:"local_path" jsonschema:"服务端本地保存路径"`
}

type jobInput struct {
	ID string `json:"id" jsonschema:"作业 ID，来自 list_jobs 或 run_blueprint 的返回"`
}

// ── 九个工具 ──

func (s *Server) listProviders(ctx context.Context, _ *mcp.CallToolRequest, _ struct{}) (*mcp.CallToolResult, any, error) {
	return s.forward(ctx, "list_providers", http.MethodGet, "/providers", nil, "")
}

func (s *Server) listBlueprints(ctx context.Context, _ *mcp.CallToolRequest, _ struct{}) (*mcp.CallToolResult, any, error) {
	return s.forward(ctx, "list_blueprints", http.MethodGet, "/blueprints", nil, "")
}

func (s *Server) getBlueprint(ctx context.Context, _ *mcp.CallToolRequest, in nameInput) (*mcp.CallToolResult, any, error) {
	if strings.TrimSpace(in.Name) == "" {
		return toolErr("400 name is required"), nil, nil
	}
	return s.forward(ctx, "get_blueprint", http.MethodGet, "/blueprints/"+urlPath(in.Name), nil, "")
}

func (s *Server) runBlueprint(ctx context.Context, _ *mcp.CallToolRequest, in runInput) (*mcp.CallToolResult, any, error) {
	id, ok := gateway.FromContext(ctx)
	if !ok {
		// 理论到不了：请求已过中间件。防御性拒绝，不裸奔。
		return toolErr("401 authorization required"), nil, nil
	}
	if strings.TrimSpace(in.Blueprint) == "" {
		return toolErr("400 blueprint is required"), nil, nil
	}
	// 代表权：请求带的 customer_id 必须过授权表，sub 不能被 customer_id 顶替
	if !s.Grants.Allows(id.Sub, in.CustomerID) {
		s.auditf("audit tool=run_blueprint sub=%s customer_id=%q result=403", id.Sub, in.CustomerID)
		return toolErr(fmt.Sprintf("403 forbidden: 令牌无权代表客户 %q，请联系管理员授权", in.CustomerID)), nil, nil
	}
	body := map[string]string{
		"customer_id": strings.TrimSpace(in.CustomerID),
		"input_path":  strings.TrimSpace(in.InputPath),
	}
	if wd := strings.TrimSpace(in.WorkDir); wd != "" {
		body["work_dir"] = wd
	}
	return s.forward(ctx, "run_blueprint", http.MethodPost, "/blueprints/"+urlPath(in.Blueprint)+"/runs", body, in.CustomerID)
}

func (s *Server) sendFile(ctx context.Context, _ *mcp.CallToolRequest, in sendInput) (*mcp.CallToolResult, any, error) {
	if strings.TrimSpace(in.Provider) == "" || strings.TrimSpace(in.LocalPath) == "" || strings.TrimSpace(in.RemotePath) == "" {
		return toolErr("400 provider, local_path and remote_path are required"), nil, nil
	}
	return s.forward(ctx, "send_file", http.MethodPost, "/transfer/send", in, "")
}

func (s *Server) receiveFile(ctx context.Context, _ *mcp.CallToolRequest, in receiveInput) (*mcp.CallToolResult, any, error) {
	if strings.TrimSpace(in.Provider) == "" || strings.TrimSpace(in.URL) == "" || strings.TrimSpace(in.LocalPath) == "" {
		return toolErr("400 provider, url and local_path are required"), nil, nil
	}
	return s.forward(ctx, "receive_file", http.MethodPost, "/transfer/receive", in, "")
}

func (s *Server) listJobs(ctx context.Context, _ *mcp.CallToolRequest, _ struct{}) (*mcp.CallToolResult, any, error) {
	return s.forward(ctx, "list_jobs", http.MethodGet, "/process/jobs", nil, "")
}

func (s *Server) getJob(ctx context.Context, _ *mcp.CallToolRequest, in jobInput) (*mcp.CallToolResult, any, error) {
	if strings.TrimSpace(in.ID) == "" {
		return toolErr("400 id is required"), nil, nil
	}
	return s.forward(ctx, "get_job", http.MethodGet, "/process/jobs/"+urlPath(in.ID), nil, "")
}

func (s *Server) getVersion(ctx context.Context, _ *mcp.CallToolRequest, _ struct{}) (*mcp.CallToolResult, any, error) {
	return s.forward(ctx, "get_version", http.MethodGet, "/version", nil, "")
}

// ── 转发 ──

// forward 把一次工具调用转成对 provider 的 HTTP 请求。
// 非 2xx 时把状态码与响应体带回工具错误（SKILL 的出错口径按状态码判）；
// 每次调用写一行审计：谁（sub）、调了什么、带没带 customer_id、结果。
func (s *Server) forward(ctx context.Context, tool, method, path string, body any, customerID string) (*mcp.CallToolResult, any, error) {
	id, _ := gateway.FromContext(ctx)

	var reader io.Reader
	if body != nil {
		data, err := json.Marshal(body)
		if err != nil {
			return toolErr("400 cannot encode request"), nil, nil
		}
		reader = bytes.NewReader(data)
	}
	req, err := http.NewRequestWithContext(ctx, method, strings.TrimRight(s.BaseURL, "/")+path, reader)
	if err != nil {
		return toolErr("500 bad upstream request"), nil, nil
	}
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}

	resp, err := s.httpClient().Do(req)
	if err != nil {
		s.auditf("audit tool=%s sub=%s customer_id=%q result=upstream_error err=%q", tool, id.Sub, customerID, err.Error())
		return toolErr("502 provider unreachable"), nil, nil
	}
	defer resp.Body.Close()
	data, err := io.ReadAll(resp.Body)
	if err != nil {
		s.auditf("audit tool=%s sub=%s customer_id=%q result=read_error", tool, id.Sub, customerID)
		return toolErr("502 provider response unreadable"), nil, nil
	}

	s.auditf("audit tool=%s sub=%s customer_id=%q status=%d", tool, id.Sub, customerID, resp.StatusCode)
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return toolErr(fmt.Sprintf("%d %s", resp.StatusCode, strings.TrimSpace(string(data)))), nil, nil
	}
	return nil, json.RawMessage(data), nil
}

// toolErr 把错误作为工具结果返回（IsError=true），Agent 按文本里的状态码判分支。
func toolErr(msg string) *mcp.CallToolResult {
	return &mcp.CallToolResult{
		Content: []mcp.Content{&mcp.TextContent{Text: msg}},
		IsError: true,
	}
}

// urlPath 转义路径段，防参数里的 / 改变请求路径。
func urlPath(s string) string {
	return strings.ReplaceAll(strings.TrimSpace(s), "/", "%2F")
}
