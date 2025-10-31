package generatecode

import (
	"context"
	defalutPrompt "react-xlsx/prompt"
	"react-xlsx/utils"

	"github.com/cloudwego/eino/components/model"
	"github.com/cloudwego/eino/components/prompt"
	"github.com/cloudwego/eino/compose"
	"github.com/cloudwego/eino/flow/agent"
	"github.com/cloudwego/eino/schema"
)

const (
	nodeKeyPrepareInput      = "prepare_input"
	nodeKeyCodeGenerateModel = "code_generate_model"
	nodeKeyExtractCode       = "extract_code" // 提取代码
)

type codeGenState struct {
	Requirement    string // 需求描述
	LastCode       string // 最后一次生成的代码
	LastError      string // 最后一次生成的错误信息
	IterationCount int    // 重试次数
	Lang           string // 生成代码的语言
}

type CodeGenConfig struct {
	CodeModel model.BaseChatModel
	Lang      string // 生成代码的语言，如 "go"、"python" 等
	Prompt    string // 自定义提示词，可选，默认使用 DefaultCodeGenPrompt
	MaxStep   int    // 最大重试次数
}

type CodeGenerateAgent struct {
	// 根据需求，生成最终代码
	runnable compose.Runnable[string, *string]
}

// NewGenerateCodeAgent 创建一个新的代码生成智能体
func NewGenerateCodeAgent(ctx context.Context, cfg *CodeGenConfig) (*CodeGenerateAgent, error) {
	var (
		genCodePrompt = cfg.Prompt
		maxStep       = cfg.MaxStep
	)
	if len(genCodePrompt) == 0 {
		genCodePrompt = defalutPrompt.DefaultCodeGenPrompt
	}
	if maxStep <= 0 {
		maxStep = 5
	}

	chatTemplate := prompt.FromMessages(schema.FString, schema.SystemMessage(genCodePrompt),
		schema.UserMessage(defalutPrompt.CodeGenMessageTemplate),
	)

	genStage := func(ctx context.Context) *codeGenState {
		return &codeGenState{
			Lang: cfg.Lang,
		}
	}

	prepareInput := func(ctx context.Context, input any) ([]*schema.Message, error) {
		_ = compose.ProcessState(ctx, func(_ context.Context, state *codeGenState) error {
			switch v := input.(type) {
			case string:
				state.Requirement = v
			default:
			}
			return nil
		})
		return []*schema.Message{schema.UserMessage("消息占位")}, nil
	}

	modelPreHandler := func(ctx context.Context, input []*schema.Message, state *codeGenState) ([]*schema.Message, error) {
		params := map[string]any{
			"lang":        state.Lang,
			"requirement": state.Requirement,
			"lastCode":    state.LastCode,
			"lastError":   state.LastError,
		}
		messages, err := chatTemplate.Format(ctx, params)
		if err != nil {
			return nil, err
		}
		return messages, nil
	}

	g := compose.NewGraph[string, *string](compose.WithGenLocalState(genStage))

	_ = g.AddLambdaNode(nodeKeyPrepareInput, compose.InvokableLambda(prepareInput), compose.WithNodeName(nodeKeyPrepareInput))
	_ = g.AddChatModelNode(nodeKeyCodeGenerateModel,
		cfg.CodeModel,
		compose.WithStatePreHandler(modelPreHandler),
		compose.WithNodeName(nodeKeyCodeGenerateModel))
	_ = g.AddLambdaNode(nodeKeyExtractCode, compose.InvokableLambda(extractCode), compose.WithNodeName(nodeKeyExtractCode))

	_ = g.AddEdge(compose.START, nodeKeyPrepareInput)
	_ = g.AddEdge(nodeKeyPrepareInput, nodeKeyCodeGenerateModel)
	_ = g.AddBranch(nodeKeyCodeGenerateModel, compose.NewGraphBranch(validateCode, map[string]bool{
		nodeKeyPrepareInput: true,
		nodeKeyExtractCode:  true,
	}))
	_ = g.AddEdge(nodeKeyExtractCode, compose.END)

	runnable, err := g.Compile(ctx, compose.WithNodeTriggerMode(compose.AnyPredecessor), compose.WithMaxRunSteps(maxStep))
	if err != nil {
		return nil, err
	}

	return &CodeGenerateAgent{
		runnable: runnable,
	}, nil
}

func validateCode(ctx context.Context, msg *schema.Message) (endNode string, err error) {
	code := msg.Content
	if code == "" {
		return nodeKeyPrepareInput, nil
	}

	chkResult, err := utils.SandboxPythonCheckSyntax(ctx, code)
	if err == nil && chkResult.Valid {
		return nodeKeyExtractCode, nil
	}

	_ = compose.ProcessState(ctx, func(_ context.Context, state *codeGenState) error {
		state.LastError = chkResult.Stderr
		state.LastCode = code
		state.IterationCount++
		return nil
	})
	return nodeKeyPrepareInput, nil
}

func extractCode(ctx context.Context, msg *schema.Message) (*string, error) {
	return &msg.Content, nil
}

func (r *CodeGenerateAgent) Generate(ctx context.Context, input string, opts ...agent.AgentOption) (output *string, err error) {
	return r.runnable.Invoke(ctx, input, agent.GetComposeOptions(opts...)...)
}

func (r *CodeGenerateAgent) Stream(ctx context.Context, input string, opts ...agent.AgentOption) (
	output *schema.StreamReader[*string], err error) {
	return r.runnable.Stream(ctx, input, agent.GetComposeOptions(opts...)...)
}
