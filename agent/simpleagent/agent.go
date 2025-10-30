package main

import (
	"context"

	rxtools "react-xlsx/tools"

	"github.com/cloudwego/eino/components/model"
	"github.com/cloudwego/eino/compose"
	"github.com/cloudwego/eino/flow/agent/react"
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
	})

	return agent, err
}
