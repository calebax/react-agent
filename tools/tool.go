package tools

import (
	"context"
	"os"
	"react-xlsx/utils"
	"react-xlsx/utils/logs"
	"time"

	tool "github.com/cloudwego/eino/components/tool"
	"github.com/cloudwego/eino/schema"
)

func GetTools(ctx context.Context) (tools []tool.BaseTool, err error) {

	// fit, err := NewFileInfoTool(ctx, &FileInfoConfig{})
	// if err != nil {
	// 	return nil, err
	// }
	// tools = append(tools, fit)

	// sts, err := NewSheetInfoTool(ctx, &SheetInfoConfig{})
	// if err != nil {
	// 	return nil, err
	// }
	// tools = append(tools, sts)

	// Text file reading tool
	ft, err := NewFileTool(ctx, &FileToolConfig{})
	if err != nil {
		return nil, err
	}
	tools = append(tools, ft)

	aiKey := os.Getenv("DS_KEY")

	modelConfig := utils.DsDefaultConfig
	modelConfig.APIKey = aiKey
	modelConfig.Timeout = 300 * time.Second

	chatModel, err := utils.NewOpenAiChatModel(ctx, modelConfig)
	if err != nil {
		logs.Errorf("创建OpenAiChatModel失败: %v", err)
	}
	cgt, err := NewCodeGeneratorTool(ctx, &CodeGeneratorConfig{
		Lang:      "python",
		CodeModel: chatModel,
	})
	if err != nil {
		return nil, err
	}
	tools = append(tools, cgt)

	// Code executor tool (executes Python in py-sandbox)
	cet, err := NewCodeExecutorTool(ctx, &CodeExecutorConfig{})
	if err != nil {
		return nil, err
	}
	tools = append(tools, cet)

	return tools, nil
}

func GenToolInfos(ctx context.Context, tools []tool.BaseTool) ([]*schema.ToolInfo, error) {
	toolInfos := make([]*schema.ToolInfo, 0, len(tools))
	for _, t := range tools {
		tl, err := t.Info(ctx)
		if err != nil {
			return nil, err
		}

		toolInfos = append(toolInfos, tl)
	}

	return toolInfos, nil
}
