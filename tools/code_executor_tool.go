package tools

import (
	"context"
	"fmt"

	rxutils "react-xlsx/utils"

	tool "github.com/cloudwego/eino/components/tool"
	toolutils "github.com/cloudwego/eino/components/tool/utils"
)

// CodeExecutorConfig defines configuration for the code executor tool.
type CodeExecutorConfig struct {
	ToolName string `json:"tool_name"` // default: code_executor_tool
	ToolDesc string `json:"tool_desc"` // default: Execute Python code in sandbox
}

// CodeExecuteRequest contains Python code to run in sandbox.
type CodeExecuteRequest struct {
	Lang string `json:"lang" jsonschema:"required,description=Programming language of the code"`
	Code string `json:"code" jsonschema:"required,description=Python code to run in py-sandbox container"`
}

// CodeExecuteResponse returns syntax check and execution results.
type CodeExecuteResponse struct {
	ExecStdout string `json:"exec_stdout"`
	ExecStderr string `json:"exec_stderr"`
	ExecExit   int    `json:"exec_exit"`
}

type codeExecutorTool struct {
	conf *CodeExecutorConfig
}

// NewCodeExecutorTool creates an InvokableTool that validates and executes Python code inside py-sandbox.
func NewCodeExecutorTool(ctx context.Context, conf *CodeExecutorConfig) (tool.InvokableTool, error) {
	if conf == nil {
		conf = &CodeExecutorConfig{}
	}
	toolName := conf.ToolName
	toolDesc := conf.ToolDesc
	if toolName == "" {
		toolName = "code_executor_tool"
	}
	if toolDesc == "" {
		toolDesc = "Execute code in sandbox"
	}

	cet := &codeExecutorTool{conf: conf}
	tl, err := toolutils.InferTool(toolName, toolDesc, cet.invoke)
	if err != nil {
		return nil, err
	}
	return tl, nil
}

func (t *codeExecutorTool) invoke(ctx context.Context, req *CodeExecuteRequest) (*CodeExecuteResponse, error) {
	if req == nil || req.Code == "" {
		return nil, fmt.Errorf("input code cannot be empty")
	}

	resp := &CodeExecuteResponse{}

	execRes, err := rxutils.SandboxPythonExec(ctx, req.Code)
	if err != nil {
		resp.ExecStderr = err.Error()
		resp.ExecExit = 1
	} else {
		resp.ExecStdout = execRes.Stdout
		resp.ExecStderr = execRes.Stderr
		resp.ExecExit = execRes.ExitCode
	}
	return resp, nil
}
