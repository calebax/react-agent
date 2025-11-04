package main

import (
	"context"
	"fmt"
	"io"
	"os"
	"react-xlsx/utils"
	"react-xlsx/utils/logs"
	"strings"
	"sync"
	"time"

	"github.com/cloudwego/eino/callbacks"
	"github.com/cloudwego/eino/compose"
	flowagent "github.com/cloudwego/eino/flow/agent"
	"github.com/cloudwego/eino/flow/agent/react"

	"github.com/cloudwego/eino/schema"
	"github.com/joho/godotenv"
)

func main() {
	ctx := context.Background()

	if err := godotenv.Load(); err != nil {
		logs.Fatalf("未找到.env文件,将使用环境变量")
	}

	// aiKey := os.Getenv("QW_KEY")
	aiKey := os.Getenv("DS_KEY")

	logs.Infof("start status: %s", "ok")
	logs.Tokenf("ai key: %s", aiKey)

	// modelConfig := utils.QWenDefaultConfig
	modelConfig := utils.DsDefaultConfig
	modelConfig.APIKey = aiKey
	modelConfig.Timeout = 300 * time.Second

	chatModel, err := utils.NewOpenAiChatModel(ctx, modelConfig)
	if err != nil {
		logs.Errorf("创建OpenAiChatModel失败: %v", err)
	}

	Files := []*FileInfo{
		{
			Name: "3466-split-sub.csv",
			Path: "data/3466-split-sub.csv",
		},
	}

	agent, err := NewReactAgent(ctx, &Config{
		ChatModel: chatModel,
		Files:     Files,
	})
	if err != nil {
		logs.Fatalf("创建Agent失败: %v", err)
	}

	// userMessage := "业务同比增长0.3以上的都有哪些"
	userMessage := "五大产业生态圈营业总收入是多少"
	// userMessage := "整体分析这个表格数据"

	// ===== 普通生成模式 =====
	fmt.Println("\n=== 普通生成 ===")
	final1, err := runAgentGenerate(ctx, agent, userMessage, nil)
	if err != nil {
		logs.Fatalf("执行失败: %v", err)
	}
	fmt.Println("\n最终输出:", final1)

	// ===== 流式模式 =====
	// fmt.Println("\n=== 流式输出 ===")
	// _, err = runAgentStream(ctx, agent, userMessage, nil)
	// if err != nil {
	// 	logs.Fatalf("执行失败: %v", err)
	// }
	// fmt.Println("\n最终输出:", final2)
}

// runAgentGenerate 普通生成模式（非流式）
func runAgentGenerate(ctx context.Context, agent *react.Agent, userMessage string, handler MessageHandler) (string, error) {
	messages := []*schema.Message{schema.UserMessage(userMessage)}
	// 使用回调记录每个节点的开始/结束以及输入/输出，避免使用 MessageFuture
	cb := callbacks.NewHandlerBuilder().
		OnStartFn(func(ctx context.Context, info *callbacks.RunInfo, input callbacks.CallbackInput) context.Context {
			fmt.Printf("=== 节点开始: %s ===\n", info.Name)
			fmt.Printf("输入: %+v\n", input)
			return ctx
		}).
		OnEndFn(func(ctx context.Context, info *callbacks.RunInfo, output callbacks.CallbackOutput) context.Context {
			fmt.Printf("=== 节点结束: %s ===\n", info.Name)
			fmt.Printf("输出: %+v\n", output)
			return ctx
		}).
		Build()

	// 非流式模式不使用 MessageFuture，直接获取最终消息，避免嵌套 Graph 关闭通道的冲突
	resultMsg, err := agent.Generate(ctx, messages, flowagent.WithComposeOptions(compose.WithCallbacks(cb)))
	if err != nil {
		return "", fmt.Errorf("生成失败: %v", err)
	}

	// 打印最终消息（如果需要中间过程，请使用流式模式）
	if handler != nil && resultMsg != nil {
		handler(resultMsg)
	} else if resultMsg != nil {
		printMsg(resultMsg)
	}

	if resultMsg == nil {
		return "", nil
	}
	return resultMsg.Content, nil
}

// runAgentStream 流式模式（逐步输出 + 异步中间消息）
func runAgentStream(ctx context.Context, agent *react.Agent, userMessage string, handler MessageHandler) (string, error) {
	option, messageFuture := react.WithMessageFuture()
	messages := []*schema.Message{schema.UserMessage(userMessage)}

	var finalOutput string
	var wg sync.WaitGroup
	// 用于协调“中间消息流”不要过早结束
	doneMain := make(chan struct{})
	// 收集不同来源的文本
	var sbMain, sbInter, sbMsgs strings.Builder

	// 启动 goroutine 处理中间消息流
	wg.Add(1)
	go func() {
		defer wg.Done()

		iter := messageFuture.GetMessageStreams()
		for {
			msgStream, hasMore, err := iter.Next()
			if err != nil {
				logs.Errorf("获取中间消息失败: %v", err)
				continue
			}
			if !hasMore {
				// 流式迭代结束（不会再有新的子流）
				fmt.Println("\n✅ 中间消息流已结束")
				return
			}

			for {
				msg, err := msgStream.Recv()
				if err != nil {
					if err == io.EOF {
						break
					}
					logs.Errorf("读取消息流失败: %v", err)
					break
				}

				if handler != nil {
					handler(msg)
				} else {
					printMsg(msg)
				}

				if msg.Role == schema.Assistant && msg.Content != "" {
					sbInter.WriteString(msg.Content)
				}
			}
			msgStream.Close()
		}
	}()

	// 同时监听非流式的中间消息（例如工具的同步返回或模型的非流段）
	wg.Add(1)
	go func() {
		defer wg.Done()
		iter := messageFuture.GetMessages()
		for {
			msg, hasMore, err := iter.Next()
			if err != nil {
				logs.Errorf("获取中间非流消息失败: %v", err)
				continue
			}
			if !hasMore {
				return
			}

			if handler != nil {
				handler(msg)
			} else {
				printMsg(msg)
			}

			if msg.Role == schema.Assistant && msg.Content != "" {
				sbMsgs.WriteString(msg.Content)
			}
		}
	}()

	// 主输出流
	stream, err := agent.Stream(ctx, messages, option)
	if err != nil {
		return "", fmt.Errorf("生成失败: %v", err)
	}

	// 持续读取主输出
	for {
		msg, err := stream.Recv()
		if err != nil {
			if err == io.EOF {
				fmt.Println("\n✅ 主输出流已结束")
				break
			}
			logs.Errorf("读取主输出流失败: %v", err)
			break
		}

		if handler != nil {
			handler(msg)
		} else {
			printMsg(msg)
		}

		sbMain.WriteString(msg.Content)
	}
	stream.Close()

	// 标记主流结束，通知中间流协程做最终判断
	close(doneMain)

	// 等待中间流全部完成
	wg.Wait()

	// 统一汇总：优先采用非流消息（完整段落），其次中间流，最后主流首段
	if sbMsgs.Len() > 0 {
		finalOutput = sbMain.String() + sbMsgs.String()
	} else if sbInter.Len() > 0 {
		finalOutput = sbMain.String() + sbInter.String()
	} else {
		finalOutput = sbMain.String()
	}
	fmt.Println("\n✅ 最终输出:", finalOutput)

	return finalOutput, nil
}

type MessageHandler func(msg *schema.Message)

func printMsg(msg *schema.Message) {
	switch msg.Role {
	case schema.Assistant:
		// fmt.Println("助手:", msg)
		if len(msg.ToolCalls) > 0 {
			fmt.Println("模型调用工具:", msg.ToolCalls[0].Function.Name)
		} else if msg.Content != "" {
			fmt.Print(msg.Content)
		}
	case schema.Tool:
		if msg.Content != "" {
			fmt.Println("工具返回:", msg.Content)
		}
	}
}
