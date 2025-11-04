package tools

import (
	"context"
	"fmt"

	gen "react-xlsx/agent/generatecode"
	"react-xlsx/utils/logs"

	"github.com/cloudwego/eino/components/model"
	tool "github.com/cloudwego/eino/components/tool"
	toolutils "github.com/cloudwego/eino/components/tool/utils"
)

// CodeGeneratorConfig defines configuration for the code generator tool.
type CodeGeneratorConfig struct {
	ToolName  string              `json:"tool_name"`  // default: code_generator_tool
	ToolDesc  string              `json:"tool_desc"`  // default: This is a code writing tool used to generate Python code
	Lang      string              `json:"lang"`       // default language, e.g., "python"
	CodeModel model.BaseChatModel `json:"code_model"` // default: deepseek
	Prompt    string              `json:"prompt"`     // optional custom system prompt
	MaxStep   int                 `json:"max_step"`   // maximum retries for generation
}

// CodeGenerateRequest is the input to generate code.
type CodeGenerateRequest struct {
	Task string `json:"task" jsonschema:"required,description=任务描述必须高度清晰、完整且详细，不仅包含任务目标和基本要求，还必须包含完成任务所需的全部上下文信息，包括用户提供的文件位置、业务名词、背景信息、相关数据及依赖条件。描述应结构化、明确、可操作，保证接收者或系统可以基于这些信息完整执行任务。禁止遗漏任何必要信息或编造数据，所有生成的程序必须仅基于已有上下文。"`
}

type codeGeneratorTool struct {
	conf  *CodeGeneratorConfig
	agent *gen.CodeGenerateAgent
}

// NewCodeGeneratorTool creates an InvokableTool that returns generated code using the GenerateCodeAgent.
func NewCodeGeneratorTool(ctx context.Context, conf *CodeGeneratorConfig) (tool.InvokableTool, error) {
	if conf == nil {
		conf = &CodeGeneratorConfig{}
	}
	toolName := conf.ToolName
	toolDesc := conf.ToolDesc
	if toolName == "" {
		toolName = "code_generator_tool"
	}
	if toolDesc == "" {
		toolDesc = `This is a code writing tool used to generate Python code.
 - If there are .xlsx or .csv Excel files in the context that need to be processed or analyzed, this tool can directly read and analyze those .xlsx or .csv files.`
	}
	if conf.CodeModel == nil {
		return nil, fmt.Errorf("code model cannot be nil")
	}

	agentCfg := &gen.CodeGenConfig{
		CodeModel: conf.CodeModel,
		Lang:      "python",
		Prompt:    conf.Prompt,
		MaxStep:   conf.MaxStep,
	}

	codeAgent, err := gen.NewGenerateCodeAgent(ctx, agentCfg)
	if err != nil {
		return nil, fmt.Errorf("create code agent failed: %w", err)
	}

	cgt := &codeGeneratorTool{conf: conf, agent: codeAgent}
	tl, err := toolutils.InferTool(toolName, toolDesc, cgt.invoke)
	if err != nil {
		return nil, err
	}
	return tl, nil
}

func (t *codeGeneratorTool) invoke(ctx context.Context, req *CodeGenerateRequest) (*string, error) {
	if req == nil || req.Task == "" {
		return nil, fmt.Errorf("input task cannot be empty")
	}
	logs.Infof("invoke code generator tool with task: %s", req.Task)

	code, err := t.agent.Generate(ctx, req.Task)
	if err != nil {
		return nil, fmt.Errorf("code generation failed: %w", err)
	}
	if code == nil || *code == "" {
		return nil, fmt.Errorf("generated code is empty")
	}

	return code, nil
}
