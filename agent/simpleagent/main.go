package main

import (
	"context"
	"fmt"
	"os"
	"react-xlsx/internal/logs"
	"react-xlsx/utils"

	"github.com/cloudwego/eino/flow/agent/react"

	"github.com/cloudwego/eino/schema"
	"github.com/joho/godotenv"
)

func main() {
	ctx := context.Background()

	if err := godotenv.Load(); err != nil {
		logs.Fatalf("未找到.env文件,将使用环境变量")
	}

	aiKey := os.Getenv("DS_KEY")

	logs.Infof("start status: %s", "ok")
	logs.Tokenf("ai key: %s", aiKey)

	modelConfig := utils.DsDefaultConfig
	modelConfig.APIKey = aiKey

	chatModel, err := utils.NewOpenAiChatModel(ctx, modelConfig)
	if err != nil {
		logs.Errorf("创建OpenAiChatModel失败: %v", err)
	}

	agent, err := NewReactAgent(ctx, &Config{
		ChatModel: chatModel,
	})
	if err != nil {
		logs.Fatalf("创建Agent失败: %v", err)
	}

	option, messageFuture := react.WithMessageFuture()

	xlsxFilePath := "/Users/caleb/Dev/projects/work/yygu/react-xlsx/data/3466-split-sub.xlsx"
	_, err = agent.Generate(ctx, []*schema.Message{schema.UserMessage("详细分析xlsx文件信息。文件地址为：" + xlsxFilePath)}, option)
	if err != nil {
		logs.Fatalf("生成失败: %v", err)
	}

	// 4. 异步获取中间消息
	iter := messageFuture.GetMessages()
	for {
		msg, hasMore, err := iter.Next()
		if err != nil {
			logs.Errorf("获取中间消息失败: %v", err)
		}
		if !hasMore {
			break
		}

		// 处理每条消息
		switch msg.Role {
		case schema.Assistant:
			if len(msg.ToolCalls) > 0 {
				fmt.Println("模型调用工具:", msg.ToolCalls[0].Function.Name)
			} else {
				fmt.Println("模型回复:", msg.Content)
			}
		case schema.Tool:
			fmt.Println("工具返回:", msg.Content)
		}
	}
}
