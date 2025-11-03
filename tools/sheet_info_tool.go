package tools

import (
	"context"
	"fmt"

	rxutils "react-xlsx/utils"

	tool "github.com/cloudwego/eino/components/tool"
	toolutils "github.com/cloudwego/eino/components/tool/utils"
)

// SheetInfoConfig defines configuration for the sheet info tool.
type SheetInfoConfig struct {
	ToolName string `json:"tool_name"` // default: sheet_info_tool
	ToolDesc string `json:"tool_desc"` // default: Extract sub-tables within a sheet
}

// SheetSubTablesRequest defines the input for retrieving sub-tables.
type SheetSubTablesRequest struct {
	FilePath   string `json:"file_path" jsonschema:"required,description=Absolute path to the Excel file (.xlsx)"`
	SheetIndex int    `json:"sheet_index" jsonschema:"required,description=Zero-based index of the sheet to inspect"`
}

// SheetSubTablesResponse wraps the list of detected sub-tables.
type SheetSubTablesResponse struct {
	SheetIndex int                `json:"sheetIndex"`
	SheetName  string             `json:"sheetName"`
	SubTables  []rxutils.SubTable `json:"subTables"`
}

type sheetInfoTool struct {
	conf *SheetInfoConfig
}

// NewSheetInfoTool creates an InvokableTool that returns sub-tables in a sheet using utils.GetSheetSubTables.
func NewSheetInfoTool(ctx context.Context, conf *SheetInfoConfig) (tool.InvokableTool, error) {
	if conf == nil {
		conf = &SheetInfoConfig{}
	}
	toolName := conf.ToolName
	toolDesc := conf.ToolDesc
	if toolName == "" {
		toolName = "sheet_info_tool"
	}
	if toolDesc == "" {
		toolDesc = "Extract sub-tables within a sheet"
	}

	stt := &sheetInfoTool{conf: conf}
	tl, err := toolutils.InferTool(toolName, toolDesc, stt.invoke)
	if err != nil {
		return nil, err
	}
	return tl, nil
}

// invoke is the core logic to get sub-tables for a given sheet.
func (t *sheetInfoTool) invoke(ctx context.Context, req *SheetSubTablesRequest) (*SheetSubTablesResponse, error) {
	if req == nil || req.FilePath == "" {
		return nil, fmt.Errorf("input file_path cannot be empty")
	}
	tables, err := rxutils.GetSheetSubTables(req.FilePath, req.SheetIndex)
	if err != nil {
		return nil, err
	}
	return &SheetSubTablesResponse{
		SheetIndex: tables.SheetIndex,
		SheetName:  tables.SheetName,
		SubTables:  tables.SubTables,
	}, nil
}
