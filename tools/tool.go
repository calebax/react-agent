package tools

import (
	"context"

	tool "github.com/cloudwego/eino/components/tool"
	"github.com/cloudwego/eino/schema"
)

func GetTools(ctx context.Context) (tools []tool.BaseTool, err error) {

	fit, err := NewFileInfoTool(ctx, &FileInfoConfig{})
	if err != nil {
		return nil, err
	}
	tools = append(tools, fit)

	sts, err := NewSheetInfoTool(ctx, &SheetInfoConfig{})
	if err != nil {
		return nil, err
	}
	tools = append(tools, sts)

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
