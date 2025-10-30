package tools

import (
	"context"
	"fmt"

	rxutils "react-xlsx/utils"

	tool "github.com/cloudwego/eino/components/tool"
	toolutils "github.com/cloudwego/eino/components/tool/utils"
)

// FileInfoConfig defines configuration for the file info tool.
type FileInfoConfig struct {
	ToolName string `json:"tool_name"` // default: file_info_tool
	ToolDesc string `json:"tool_desc"` // default: Get basic info of an Excel file
}

// FileInfoRequest defines the input for retrieving file info.
type FileInfoRequest struct {
	FilePath string `json:"file_path" jsonschema:"required,description=Absolute path to the Excel file (.xlsx)"`
}

type fileInfoTool struct {
	conf *FileInfoConfig
}

// NewFileInfoTool creates an InvokableTool that returns Excel file metadata using utils.GetFileInfo.
func NewFileInfoTool(ctx context.Context, conf *FileInfoConfig) (tool.InvokableTool, error) {
	if conf == nil {
		conf = &FileInfoConfig{}
	}
	toolName := conf.ToolName
	toolDesc := conf.ToolDesc
	if toolName == "" {
		toolName = "file_info_tool"
	}
	if toolDesc == "" {
		toolDesc = "Get basic info of an Excel file"
	}

	fit := &fileInfoTool{conf: conf}
	tl, err := toolutils.InferTool(toolName, toolDesc, fit.invoke)
	if err != nil {
		return nil, err
	}
	return tl, nil
}

// invoke is the core logic to get file info.
func (t *fileInfoTool) invoke(ctx context.Context, req *FileInfoRequest) (*rxutils.FileInfo, error) {
	if req == nil || req.FilePath == "" {
		return nil, fmt.Errorf("input file_path cannot be empty")
	}
	return rxutils.GetFileInfo(req.FilePath)
}
