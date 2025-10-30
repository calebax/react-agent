package utils

import (
	"encoding/json"
	"fmt"
	"testing"

	"github.com/xuri/excelize/v2"
)

// createTestExcelFile 创建测试用的Excel文件
func createTestExcelFile(t *testing.T) string {
	filePath := "../data/3466-split-sub.xlsx"
	return filePath
}

func TestGetFileInfo(t *testing.T) {
	// 创建测试文件
	filePath := createTestExcelFile(t)

	// 测试GetFileInfo函数
	fileInfo, err := GetFileInfo(filePath)
	if err != nil {
		t.Fatalf("GetFileInfo失败: %v", err)
	}

	PrintAsJSON(t, ">>> fileInfo JSON:", fileInfo)

	if fileInfo.SheetCount != 2 {
		t.Errorf("期望工作表数量为 2, 实际为 %d", fileInfo.SheetCount)
	}

	// 验证第一个工作表
	if len(fileInfo.Sheets) > 0 {
		sheet1 := fileInfo.Sheets[0]
		if sheet1.SheetIndex != 0 {
			t.Errorf("期望第一个工作表索引为 0, 实际为 %d", sheet1.SheetIndex)
		}
		if sheet1.SheetName != "全市和分区" {
			t.Errorf("期望第一个工作表名称为 '全市和分区', 实际为 '%s'", sheet1.SheetName)
		}
		if sheet1.RowCount <= 0 {
			t.Errorf("期望第一个工作表行数大于 0, 实际为 %d", sheet1.RowCount)
		}
		if sheet1.ColCount <= 0 {
			t.Errorf("期望第一个工作表列数大于 0, 实际为 %d", sheet1.ColCount)
		}
	}

}

func TestGetFileInfo_FileNotExists(t *testing.T) {
	// 测试文件不存在的情况
	_, err := GetFileInfo("nonexistent.xlsx")
	if err == nil {
		t.Error("期望返回错误，但没有返回")
	}
}

func TestGetSheetSubTables(t *testing.T) {
	// 创建测试文件
	filePath := createTestExcelFile(t)

	// 测试第一个工作表
	subTables, err := GetSheetSubTables(filePath, 0)
	if err != nil {
		t.Fatalf("GetSheetSubTables失败: %v", err)
	}

	// 打印调试信息
	t.Logf("识别出 %d 个子表", len(subTables))
	for i, table := range subTables {
		PrintAsJSON(t, ">>> subTable JSON:", table)
		t.Logf("子表 %d: 标题='%s', 数据范围='%s', 列头=%v", i, table.Title, table.DataRange, table.ColumnHeaders)
	}

	// 验证
}

// 识别内容区域
func TestDetectSubTables(t *testing.T) {
	// 创建测试文件
	filePath := createTestExcelFile(t)
	f, err := excelize.OpenFile(filePath)
	if err != nil {
		t.Fatalf("打开文件失败: %v", err)
	}
	defer f.Close()

	// 测试第一个工作表
	rects, err := DetectSubTables(f, "全市和分区")
	if err != nil {
		t.Fatalf("DetectSubTables失败: %v", err)
	}

	// 打印调试信息
	t.Logf("识别出 %d 个子表区域", len(rects))
	for i, rect := range rects {
		PrintAsJSON(t, fmt.Sprintf("%d >>> rect JSON:", i), rect)
	}

}

func PrintAsJSON(t *testing.T, prefix string, v any) {
	t.Helper() // 标记为辅助函数，让测试报错指向调用处

	data, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		t.Fatalf("JSON 序列化失败: %v", err)
	}

	if prefix != "" {
		t.Logf("%s\n%s", prefix, data)
	} else {
		t.Logf("\n%s", data)
	}
}
