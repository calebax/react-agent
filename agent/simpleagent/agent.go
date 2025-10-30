package main

import (
	"context"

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
	})

	return agent, err
}
