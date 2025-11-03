package main

import (
	"context"
	"encoding/json"
	"io"
	"time"

	rxtools "react-xlsx/tools"

	defalutPrompt "react-xlsx/prompt"

	"github.com/cloudwego/eino/components/model"
	"github.com/cloudwego/eino/components/prompt"
	"github.com/cloudwego/eino/compose"
	"github.com/cloudwego/eino/flow/agent/react"
	"github.com/cloudwego/eino/schema"
)

type Config struct {
	ChatModel model.ToolCallingChatModel
	Files     []*FileInfo
}

type FileInfo struct {
	Name string
	Path string
	Desc string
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

	chatTemplate := prompt.FromMessages(schema.FString,
		schema.SystemMessage(defalutPrompt.ReactPromptTemplate))

	files, err := json.Marshal(cfg.Files)
	if err != nil {
		return nil, err
	}

	agent, err := react.NewAgent(ctx, &react.AgentConfig{
		ToolCallingModel: cfg.ChatModel,
		ToolsConfig:      tools,
		MessageModifier: func(ctx context.Context, input []*schema.Message) []*schema.Message {
			params := map[string]any{
				"date":  time.Now().Format("2006-01-02"),
				"files": string(files),
			}
			messages, e := chatTemplate.Format(ctx, params)
			if e != nil {
				return input
			}

			res := make([]*schema.Message, 0, len(input)+len(messages))

			res = append(res, messages...)
			res = append(res, input...)
			return res
		},
		// 更宽松的工具调用判定：允许在首个chunk之外出现工具调用
		StreamToolCallChecker: func(_ context.Context, sr *schema.StreamReader[*schema.Message]) (bool, error) {
			defer sr.Close()
			hasTool := false
			for {
				msg, e := sr.Recv()
				if e != nil {
					if e == io.EOF {
						break
					}
					return false, e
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
