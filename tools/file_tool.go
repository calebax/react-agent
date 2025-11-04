package tools

import (
	"context"
	"fmt"
	"io"
	"os"
	"path/filepath"

	tool "github.com/cloudwego/eino/components/tool"
	toolutils "github.com/cloudwego/eino/components/tool/utils"
)

// FileToolConfig defines configuration for the text file reading tool.
type FileToolConfig struct {
	ToolName        string `json:"tool_name"`         // default: file_tool
	ToolDesc        string `json:"tool_desc"`         // default: Read text file content
	DefaultMaxBytes int    `json:"default_max_bytes"` // default: 30KB
}

// FileReadRequest defines the input for reading a text file.
type FileReadRequest struct {
	FileName string `json:"file_name" jsonschema:"required,description=读取文件时，一定是历史对话中已经写入的文件名称。所有文件名称都需要唯一。"`
}

// FileReadResponse contains the file reading result.
type FileReadResponse struct {
	Content   string `json:"content"`
	Truncated bool   `json:"truncated"`
	BytesRead int    `json:"bytes_read"`
	FileSize  int64  `json:"file_size"`
}

type fileTool struct {
	conf *FileToolConfig
}

// NewFileTool creates an InvokableTool that reads text file content with safe limits.
func NewFileTool(ctx context.Context, conf *FileToolConfig) (tool.InvokableTool, error) {
	if conf == nil {
		conf = &FileToolConfig{}
	}
	toolName := conf.ToolName
	toolDesc := conf.ToolDesc
	if toolName == "" {
		toolName = "file_tool"
	}
	if toolDesc == "" {
		toolDesc = `是一个文件读取的工具。
- 当获取了大量的内容的时候，将内容的核心数据和结果进行总结。
- 不支持读取以 .xlsx 后缀的文件，禁止使用该工具读取 .xlsx 后缀的文件
- 不支持直接读取.png，.img，.jpg，.doc，.pdf，.ppt 诸如此类的非平文本类文件
`
	}
	if conf.DefaultMaxBytes <= 0 {
		conf.DefaultMaxBytes = 30 * 1024 // 30KB
	}

	ft := &fileTool{conf: conf}
	tl, err := toolutils.InferTool(toolName, toolDesc, ft.invoke)
	if err != nil {
		return nil, err
	}
	return tl, nil
}

func (t *fileTool) invoke(ctx context.Context, req *FileReadRequest) (*FileReadResponse, error) {
	if req == nil || req.FileName == "" {
		return nil, fmt.Errorf("input file_name cannot be empty")
	}

	// Resolve and validate path
	path := resolveProjectPath(req.FileName)

	info, err := os.Stat(path)
	if err != nil {
		return nil, fmt.Errorf("stat file failed: %w", err)
	}
	if info.IsDir() {
		return nil, fmt.Errorf("path is a directory, not a file")
	}

	// Open file
	f, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("open file failed: %w", err)
	}
	defer f.Close()

	// Detect binary quickly: read a small sample and check for NUL bytes
	sample := make([]byte, 1024)
	n, _ := f.Read(sample)
	if containsNUL(sample[:n]) {
		return nil, fmt.Errorf("file appears to be binary; only text files are supported")
	}
	// Reset to start
	if _, err := f.Seek(0, io.SeekStart); err != nil {
		return nil, fmt.Errorf("seek failed: %w", err)
	}

	maxBytes := t.conf.DefaultMaxBytes

	// Read up to maxBytes
	lr := io.LimitReader(f, int64(maxBytes))
	data, err := io.ReadAll(lr)
	if err != nil {
		return nil, fmt.Errorf("read file failed: %w", err)
	}

	resp := &FileReadResponse{
		Content:   string(data),
		BytesRead: len(data),
		FileSize:  info.Size(),
		Truncated: info.Size() > int64(len(data)),
	}
	return resp, nil
}

func resolveProjectPath(fileName string) string {
	wd, err := os.Getwd()
	if err != nil {
		return ""
	}

	fullPath := filepath.Join(wd, "data", fileName)
	return fullPath
}

func containsNUL(b []byte) bool {
	for _, c := range b {
		if c == 0x00 {
			return true
		}
	}
	return false
}
