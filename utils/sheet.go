package utils

import (
	"fmt"
	"path/filepath"
	"strings"

	"github.com/xuri/excelize/v2"
)

// SheetInfo 表示单个工作表的信息
type SheetInfo struct {
	SheetIndex int    `json:"sheetIndex"`
	SheetName  string `json:"sheetName"`
	RowCount   int    `json:"rowCount"`
	ColCount   int    `json:"colCount"`
}

// FileInfo 表示Excel文件的基本信息
type FileInfo struct {
	FileName   string      `json:"fileName"`
	SheetCount int         `json:"sheetCount"`
	Sheets     []SheetInfo `json:"sheets"`
}

// SubTable 表示一个子表的信息
type SubTable struct {
	Title       string     `json:"title"`       // 子表标题（来自合并单元格）
	DataRange   string     `json:"dataRange"`   // 数据区域范围，如"A1:C10"
	ColumnHeaders []string `json:"columnHeaders"` // 列头
	RowHeaders    []string `json:"rowHeaders"`    // 行头
	Data        [][]string `json:"data"`        // 实际数据
}

// GetFileInfo 根据传递xlsx文件的路径，返回文件名，总sheet数，每个sheet的名称，总行数，总列数
func GetFileInfo(filePath string) (*FileInfo, error) {
	// 打开Excel文件
	f, err := excelize.OpenFile(filePath)
	if err != nil {
		return nil, fmt.Errorf("打开文件失败: %v", err)
	}
	defer func() {
		if err := f.Close(); err != nil {
			fmt.Printf("关闭文件失败: %v\n", err)
		}
	}()

	// 获取文件名（不包含路径）
	fileName := filepath.Base(filePath)

	// 获取所有工作表名称
	sheetNames := f.GetSheetList()
	sheetCount := len(sheetNames)

	// 创建工作表信息数组
	sheets := make([]SheetInfo, 0, sheetCount)

	for i, sheetName := range sheetNames {
		// 获取工作表的使用范围
		rows, err := f.GetRows(sheetName)
		if err != nil {
			// 如果获取失败，添加一个空的工作表信息
			sheets = append(sheets, SheetInfo{
				SheetIndex: i,
				SheetName:  sheetName,
				RowCount:   0,
				ColCount:   0,
			})
			continue
		}

		// 计算当前sheet的行数和列数
		sheetRows := len(rows)
		sheetCols := 0
		for _, row := range rows {
			if len(row) > sheetCols {
				sheetCols = len(row)
			}
		}

		// 添加工作表信息
		sheets = append(sheets, SheetInfo{
			SheetIndex: i,
			SheetName:  sheetName,
			RowCount:   sheetRows,
			ColCount:   sheetCols,
		})
	}

	return &FileInfo{
		FileName:   fileName,
		SheetCount: sheetCount,
		Sheets:     sheets,
	}, nil
}

// GetSheetSubTables 根据传入的文件路径，以及sheet下标，获取其中每个子表的数据区域
func GetSheetSubTables(filePath string, sheetIndex int) ([]SubTable, error) {
	// 打开Excel文件
	f, err := excelize.OpenFile(filePath)
	if err != nil {
		return nil, fmt.Errorf("打开文件失败: %v", err)
	}
	defer func() {
		if err := f.Close(); err != nil {
			fmt.Printf("关闭文件失败: %v\n", err)
		}
	}()

	// 获取所有工作表名称
	sheetNames := f.GetSheetList()
	if sheetIndex < 0 || sheetIndex >= len(sheetNames) {
		return nil, fmt.Errorf("sheet索引超出范围: %d", sheetIndex)
	}

	sheetName := sheetNames[sheetIndex]

	// 获取工作表的所有数据
	rows, err := f.GetRows(sheetName)
	if err != nil {
		return nil, fmt.Errorf("读取sheet数据失败: %v", err)
	}

	if len(rows) == 0 {
		return []SubTable{}, nil
	}

	// 获取合并单元格信息
	mergedCells, err := f.GetMergeCells(sheetName)
	if err != nil {
		mergedCells = []excelize.MergeCell{} // 如果获取失败，使用空切片
	}

	// 标准化数据，确保所有行都有相同的列数
	maxCols := 0
	for _, row := range rows {
		if len(row) > maxCols {
			maxCols = len(row)
		}
	}

	// 填充空单元格，确保矩阵完整
	normalizedRows := make([][]string, len(rows))
	for i, row := range rows {
		normalizedRows[i] = make([]string, maxCols)
		copy(normalizedRows[i], row)
	}

	// 识别子表区域
	subTables := identifySubTables(normalizedRows, mergedCells)

	return subTables, nil
}

// identifySubTables 识别子表区域
func identifySubTables(data [][]string, mergedCells []excelize.MergeCell) []SubTable {
	if len(data) == 0 {
		return []SubTable{}
	}

	rows := len(data)
	cols := len(data[0])
	
	// 创建访问标记矩阵
	visited := make([][]bool, rows)
	for i := range visited {
		visited[i] = make([]bool, cols)
	}

	// 标记所有合并单元格区域，避免从标题开始识别数据
	for _, mergeCell := range mergedCells {
		startCol, startRow, _ := excelize.CellNameToCoordinates(mergeCell.GetStartAxis())
		endCol, endRow, _ := excelize.CellNameToCoordinates(mergeCell.GetEndAxis())
		
		// 标记合并单元格区域为已访问（这样就不会从标题开始识别数据）
		for r := startRow - 1; r < endRow && r < rows; r++ {
			for c := startCol - 1; c < endCol && c < cols; c++ {
				if r >= 0 && c >= 0 {
					visited[r][c] = true
				}
			}
		}
	}

	var subTables []SubTable

	// 遍历所有单元格，寻找数据区域
	for r := 0; r < rows; r++ {
		// 跳过空行
		if isEmptyRow(data[r]) {
			continue
		}
		
		for c := 0; c < cols; c++ {
			if !visited[r][c] && strings.TrimSpace(data[r][c]) != "" {
				// 发现一个新的数据区域
				subTable := extractSubTable(data, visited, r, c, mergedCells)
				if len(subTable.Data) > 0 {
					subTables = append(subTables, subTable)
				}
			}
		}
	}

	return subTables
}

// isEmptyRow 检查是否为空行
func isEmptyRow(row []string) bool {
	for _, cell := range row {
		if strings.TrimSpace(cell) != "" {
			return false
		}
	}
	return true
}

// extractSubTable 提取单个子表
func extractSubTable(data [][]string, visited [][]bool, startRow, startCol int, mergedCells []excelize.MergeCell) SubTable {
	rows := len(data)
	cols := len(data[0])

	// 找到连续数据区域的边界，但遇到空行就停止
	minRow, maxRow := startRow, startRow
	minCol, maxCol := startCol, startCol

	// 使用队列进行广度优先搜索，找到连续的非空区域
	queue := [][2]int{{startRow, startCol}}
	visited[startRow][startCol] = true

	for len(queue) > 0 {
		current := queue[0]
		queue = queue[1:]
		r, c := current[0], current[1]

		// 更新边界
		if r < minRow {
			minRow = r
		}
		if r > maxRow {
			maxRow = r
		}
		if c < minCol {
			minCol = c
		}
		if c > maxCol {
			maxCol = c
		}

		// 检查四个方向的相邻单元格
		directions := [][2]int{{-1, 0}, {1, 0}, {0, -1}, {0, 1}}
		for _, dir := range directions {
			nr, nc := r+dir[0], c+dir[1]
			if nr >= 0 && nr < rows && nc >= 0 && nc < cols &&
				!visited[nr][nc] && strings.TrimSpace(data[nr][nc]) != "" {
				
				// 检查是否跨越了空行（如果向下移动且中间有空行，则不添加）
				if dir[0] > 0 { // 向下移动
					hasEmptyRowBetween := false
					for checkRow := r + 1; checkRow < nr; checkRow++ {
						if isEmptyRow(data[checkRow]) {
							hasEmptyRowBetween = true
							break
						}
					}
					if hasEmptyRowBetween {
						continue
					}
				}
				
				visited[nr][nc] = true
				queue = append(queue, [2]int{nr, nc})
			}
		}
	}

	// 寻找标题（在数据区域上方的合并单元格）
	title := findTitle(mergedCells, minRow, minCol, maxCol)

	// 提取数据
	subTableData := make([][]string, maxRow-minRow+1)
	for i := range subTableData {
		subTableData[i] = make([]string, maxCol-minCol+1)
		for j := range subTableData[i] {
			subTableData[i][j] = data[minRow+i][minCol+j]
		}
	}

	// 提取列头（第一行）和行头（第一列）
	var columnHeaders, rowHeaders []string
	if len(subTableData) > 0 {
		// 列头是第一行的数据
		columnHeaders = make([]string, len(subTableData[0]))
		copy(columnHeaders, subTableData[0])
		
		// 行头是每行的第一列数据
		rowHeaders = make([]string, len(subTableData))
		for i, row := range subTableData {
			if len(row) > 0 {
				rowHeaders[i] = row[0]
			}
		}
	}

	// 生成数据范围字符串
	startCell, _ := excelize.CoordinatesToCellName(minCol+1, minRow+1)
	endCell, _ := excelize.CoordinatesToCellName(maxCol+1, maxRow+1)
	dataRange := fmt.Sprintf("%s:%s", startCell, endCell)

	return SubTable{
		Title:         title,
		DataRange:     dataRange,
		ColumnHeaders: columnHeaders,
		RowHeaders:    rowHeaders,
		Data:          subTableData,
	}
}

// findTitle 在数据区域上方寻找合并单元格作为标题
func findTitle(mergedCells []excelize.MergeCell, dataMinRow, dataMinCol, dataMaxCol int) string {
	var bestTitle string
	bestDistance := 1000 // 用于找到最接近数据区域的标题
	
	for _, mergeCell := range mergedCells {
		// 解析合并单元格的范围
		startCol, _, err1 := excelize.CellNameToCoordinates(mergeCell.GetStartAxis())
		endCol, endRow, err2 := excelize.CellNameToCoordinates(mergeCell.GetEndAxis())
		
		if err1 != nil || err2 != nil {
			continue
		}

		// 检查合并单元格是否在数据区域上方或包含数据区域，并且跨越多列
		if endRow <= dataMinRow+1 && // 在数据区域上方或紧邻
			startCol <= dataMinCol+1 && endCol >= dataMinCol+1 && // 与数据区域有列重叠
			endCol > startCol { // 确实是合并单元格（跨越多列）
			
			distance := dataMinRow + 1 - endRow
			if distance >= 0 && distance < bestDistance {
				bestDistance = distance
				bestTitle = strings.TrimSpace(mergeCell.GetCellValue())
			}
		}
	}
	return bestTitle
}