package main

import (
	"encoding/json"
	"fmt"
	"log"

	"react-xlsx/utils"
)

func main() {
	// 示例：使用Excel文件处理功能
	
	// 注意：这里使用一个示例文件路径，实际使用时请替换为真实的Excel文件路径
	filePath := "example.xlsx"
	
	fmt.Println("=== Excel文件信息获取示例 ===")
	
	// 1. 获取文件基本信息
	fileInfo, err := utils.GetFileInfo(filePath)
	if err != nil {
		log.Printf("获取文件信息失败: %v", err)
		log.Println("请确保文件路径正确且文件存在")
		return
	}
	
	// 打印文件信息
	fileInfoJSON, _ := json.MarshalIndent(fileInfo, "", "  ")
	fmt.Printf("文件信息:\n%s\n\n", fileInfoJSON)
	
	// 打印每个工作表的详细信息
	fmt.Println("工作表详细信息:")
	for _, sheet := range fileInfo.Sheets {
		fmt.Printf("  工作表 %d: %s (行数: %d, 列数: %d)\n", 
			sheet.SheetIndex, sheet.SheetName, sheet.RowCount, sheet.ColCount)
	}
	
	fmt.Println("=== 子表数据提取示例 ===")
	
	// 2. 提取第一个工作表的子表数据
	subTables, err := utils.GetSheetSubTables(filePath, 0)
	if err != nil {
		log.Printf("提取子表数据失败: %v", err)
		return
	}
	
	// 打印子表信息
	for i, subTable := range subTables {
		fmt.Printf("子表 %d:\n", i+1)
		fmt.Printf("  标题: %s\n", subTable.Title)
		fmt.Printf("  数据范围: %s\n", subTable.DataRange)
		fmt.Printf("  列头: %v\n", subTable.ColumnHeaders)
		fmt.Printf("  行头: %v\n", subTable.RowHeaders)
		fmt.Printf("  数据行数: %d\n", len(subTable.Data))
		fmt.Printf("  数据列数: %d\n", len(subTable.ColumnHeaders))
		
		// 打印前几行数据作为示例
		fmt.Println("  数据预览:")
		for j, row := range subTable.Data {
			if j >= 3 { // 只显示前3行
				fmt.Println("    ...")
				break
			}
			fmt.Printf("    %v\n", row)
		}
		fmt.Println()
	}
	
	fmt.Printf("总共识别出 %d 个子表\n", len(subTables))
}