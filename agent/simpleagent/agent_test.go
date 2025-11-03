package main

import (
	"context"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"react-xlsx/tools"
	"react-xlsx/utils"
	"react-xlsx/utils/logs"
	"testing"
	"time"

	"github.com/cloudwego/eino/components/tool"
	"github.com/cloudwego/eino/compose"
	"github.com/cloudwego/eino/flow/agent/react"
	"github.com/cloudwego/eino/schema"
	"github.com/joho/godotenv"
)

func TestGenCode(t *testing.T) {
	ctx := context.Background()

	if err := godotenv.Load(filepath.Join("..", "..", ".env")); err != nil {
		logs.Fatalf("未找到.env文件,将使用环境变量")
	}
	aiKey := os.Getenv("DS_KEY")

	if len(aiKey) == 0 {
		t.Skip("DS_KEY not set, skipping TestGenCode")
	}

	logs.Infof("start status: %s", "ok")
	logs.Tokenf("ai key: %s", aiKey)

	modelConfig := utils.DsDefaultConfig
	modelConfig.APIKey = aiKey
	modelConfig.Timeout = 300 * time.Second

	chatModel, err := utils.NewOpenAiChatModel(ctx, modelConfig)
	if err != nil {
		logs.Errorf("创建OpenAiChatModel失败: %v", err)
	}

	chatTools := []tool.BaseTool{}

	codeGenConfig := &tools.CodeGeneratorConfig{
		CodeModel: chatModel,
		Lang:      "python",
	}
	codeAgent, _ := tools.NewCodeGeneratorTool(ctx, codeGenConfig)
	chatTools = append(chatTools, codeAgent)

	cet, _ := tools.NewCodeExecutorTool(ctx, &tools.CodeExecutorConfig{})
	chatTools = append(chatTools, cet)

	agent, err := react.NewAgent(ctx, &react.AgentConfig{
		ToolCallingModel: chatModel,
		ToolsConfig: compose.ToolsNodeConfig{
			Tools: chatTools,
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
	if err != nil {
		logs.Fatalf("创建Agent失败: %v", err)
	}

	t.Run("TestGenerateCode_CalcOddSumUnder100", func(t *testing.T) {
		result, err := agent.Generate(ctx, []*schema.Message{schema.UserMessage("计算100以内的奇数和")})
		if err != nil {
			t.Fatalf("代码生成失败: %v", err)
		}
		fmt.Println("\n最终输出:", result)

	})

}
