package main

import (
    "context"
    "io"

    rxtools "react-xlsx/tools"

    "github.com/cloudwego/eino/components/model"
    "github.com/cloudwego/eino/compose"
    "github.com/cloudwego/eino/flow/agent/react"
    "github.com/cloudwego/eino/schema"
)

type Config struct {
	ChatModel model.ToolCallingChatModel
}

func NewReactAgent(ctx context.Context, cfg *Config) (*react.Agent, error) {
	//绑定工具
	todoTools, err := rxtools.GetTools(ctx)
	if err != nil {
		return nil, err
	}

	tools := compose.ToolsNodeConfig{
		Tools: todoTools,
	}

    agent, err := react.NewAgent(ctx, &react.AgentConfig{
        ToolCallingModel: cfg.ChatModel,
        ToolsConfig:      tools,
        MessageModifier: func(ctx context.Context, input []*schema.Message) []*schema.Message {
            res := make([]*schema.Message, 0, len(input)+1)
            res = append(res, schema.SystemMessage("你是一名数据分析与编程专家，可以结合你获取到的文件信息，生成一段满足分析需求，并且安全可执行的Python代码"))
            res = append(res, input...)
            return res
        },
        // 更宽松的工具调用判定：允许在首个chunk之外出现工具调用
        StreamToolCallChecker: func(_ context.Context, sr *schema.StreamReader[*schema.Message]) (bool, error) {
            defer sr.Close()
            hasTool := false
            for {
                msg, err := sr.Recv()
                if err != nil {
                    if err == io.EOF {
                        break
                    }
                    return false, err
                }
                if len(msg.ToolCalls) > 0 {
                    hasTool = true
                    // 不立刻返回，继续读到EOF以保持一致行为
                }
            }
            return hasTool, nil
        },
    })

	return agent, err
}
