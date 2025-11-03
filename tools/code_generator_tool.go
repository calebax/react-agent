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
	Task string `json:"task" jsonschema:"required,description=The task description should not only include the task objectives and relevant requirements but also provide detailed information necessary to complete the task. 'Detailed' means it must contain all relevant content mentioned in the context, including user-provided business terms, background information, data, and other related details. The goal is to ensure the description is clear, well-structured, and sufficient to guide the completion of the task. A complete task is defined as one in which all dependencies are explicitly stated, with no ambiguity and no missing information - the details provided should be fully sufficient to accomplish the task. Do not fabricate any data - all generated programs must be based solely on the information already available in the context."`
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
