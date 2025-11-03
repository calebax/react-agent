package utils

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/xuri/excelize/v2"
)

// FileInfo 表示Excel文件的基本信息
type FileInfo struct {
	FileName   string      `json:"fileName"`
	SheetCount int         `json:"sheetCount"`
	Sheets     []SheetInfo `json:"sheets"`
}

// SheetInfo 表示单个工作表的信息
type SheetInfo struct {
	SheetIndex int        `json:"sheetIndex"`
	SheetName  string     `json:"sheetName"`
	RowCount   int        `json:"rowCount"`
	ColCount   int        `json:"colCount"`
	Preview    [][]string `json:"preview"`
}

// SubTable 表示一个子表的信息
type SubTable struct {
	MergedCellTitle string     `json:"mergedCellTitle"` // 子表标题（首行存在合并单元格情况，视为title）
	DataRange       string     `json:"dataRange"`       // 数据区域范围，如"A1:C10"
	ColHeaders      []string   `json:"columnHeaders"`   // 列头
	SubColHeaders   []string   `json:"subHeaders"`      // 子列头（如果存在）
	RowHeaders      []string   `json:"rowHeaders"`      // 行头
	PreviewData     [][]string `json:"previewData"`     // 预览前5行数据
	StartRowIdx     int        `json:"startRowIdx"`
	EndRowIdx       int        `json:"endRowIdx"`
	StartColIdx     int        `json:"startColIdx"`
	EndColIdx       int        `json:"endColIdx"`
}

type SheetDataPreview struct {
	SheetIndex int        `json:"sheetIndex"`
	SheetName  string     `json:"sheetName"`
	SubTables  []SubTable `json:"subTables"`
}

// GetFileInfo 根据传递xlsx文件的路径，返回文件名，总sheet数，每个sheet的名称，总行数，总列数
func GetFileInfo(filePath string) (*FileInfo, error) {
	// 解析项目路径
	fullPath := resolveProjectPath(filePath)
	// 打开Excel文件
	f, err := excelize.OpenFile(fullPath)
	if err != nil {
		return nil, fmt.Errorf("打开文件失败: %v", err)
	}
	defer f.Close()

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
				Preview:    [][]string{},
			})
			continue
		}

		// 计算当前sheet的行数和列数
		rowCount := len(rows)
		colCount := 0
		for _, r := range rows {
			if len(r) > colCount {
				colCount = len(r)
			}
		}

		// 获取前5行（或不足5行则全取）
		previewRows := make([][]string, 0, 5)
		maxRows := 5
		if rowCount < 5 {
			maxRows = rowCount
		}
		for j := 0; j < maxRows; j++ {
			previewRows = append(previewRows, rows[j])
		}

		sheets = append(sheets, SheetInfo{
			SheetIndex: i,
			SheetName:  sheetName,
			RowCount:   rowCount,
			ColCount:   colCount,
			Preview:    previewRows,
		})
	}

	return &FileInfo{
		FileName:   fileName,
		SheetCount: sheetCount,
		Sheets:     sheets,
	}, nil
}

func GetSheetSubTables(filePath string, sheetIndex int) (*SheetDataPreview, error) {
	// 解析项目路径
	fullPath := resolveProjectPath(filePath)
	// 打开Excel文件
	f, err := excelize.OpenFile(fullPath)
	if err != nil {
		return nil, fmt.Errorf("打开文件失败: %v", err)
	}
	defer f.Close()

	sheetNames := f.GetSheetList()
	if sheetIndex < 0 || sheetIndex >= len(sheetNames) {
		return nil, fmt.Errorf("sheet索引超出范围: %d", sheetIndex)
	}
	sheetName := sheetNames[sheetIndex]

	// 检测子表区域（可换成 FloodFill 或 RectScan）
	sheetRects, err := DetectSubTables(f, sheetName)
	if err != nil {
		return nil, err
	}

	// 获取合并单元格信息
	mergedCells, err := f.GetMergeCells(sheetName)
	if err != nil {
		mergedCells = []excelize.MergeCell{}
	}

	subTables := make([]SubTable, 0, len(sheetRects))

	for _, rect := range sheetRects {
		startRowIdx, endRowIdx := rect.RowStartIdx, rect.RowEndIdx
		startColIdx, endColIdx := rect.ColStartIdx, rect.ColEndIdx

		firstNonMergedRowIdx := FindFirstNonMergedRow(mergedCells, startRowIdx, endRowIdx, startColIdx, endColIdx)

		title, colHeaders, subColHeaders := ParseHeaderLayers(f, sheetName, startRowIdx, firstNonMergedRowIdx, startColIdx, endColIdx)

		rowHeaders := make([]string, 0, endRowIdx-firstNonMergedRowIdx+1)
		for r := firstNonMergedRowIdx; r <= endRowIdx; r++ {
			cellName, _ := excelize.CoordinatesToCellName(startColIdx+1, r+1)
			val, _ := f.GetCellValue(sheetName, cellName)
			rowHeaders = append(rowHeaders, val)
		}

		// 数据预览（前5行）
		previewStart := firstNonMergedRowIdx + 1
		previewEnd := min(previewStart+5, endRowIdx)
		previewData := [][]string{}
		for r := previewStart; r <= previewEnd; r++ {
			rowData := getRowValues(f, sheetName, r, startColIdx, endColIdx)
			if len(rowData) > 0 {
				previewData = append(previewData, rowData)
			}
		}

		subTables = append(subTables, SubTable{
			MergedCellTitle: title,
			ColHeaders:      colHeaders,
			SubColHeaders:   subColHeaders,
			RowHeaders:      rowHeaders,
			PreviewData:     previewData,
			DataRange:       rect.DataRange,
			StartRowIdx:     startRowIdx,
			EndRowIdx:       endRowIdx,
			StartColIdx:     startColIdx,
			EndColIdx:       endColIdx,
		})
	}

	return &SheetDataPreview{
		SheetIndex: sheetIndex,
		SheetName:  sheetName,
		SubTables:  subTables,
	}, nil
}

type Rect struct {
	DataRange   string `json:"dataRange"`
	RowStartIdx int    `json:"rowStartIdx"`
	RowEndIdx   int    `json:"rowEndIdx"`
	ColStartIdx int    `json:"colStartIdx"`
	ColEndIdx   int    `json:"colEndIdx"`
}

// Flood Fill, 后续调整矩形扫描再处理相邻区域合并
func DetectSubTables(f *excelize.File, sheet string) ([]Rect, error) {
	rows, err := f.GetRows(sheet)
	if err != nil {
		return nil, err
	}

	rowCount := len(rows)
	if rowCount == 0 {
		return nil, nil
	}

	colCount := 0
	for _, r := range rows {
		if len(r) > colCount {
			colCount = len(r)
		}
	}

	// 标记非空单元格
	grid := make([][]bool, rowCount)
	visited := make([][]bool, rowCount)
	for i := range grid {
		grid[i] = make([]bool, colCount)
		visited[i] = make([]bool, colCount)
		for j := range grid[i] {
			if j < len(rows[i]) && rows[i][j] != "" {
				grid[i][j] = true
			}
		}
	}

	var regions []Rect
	dirs := [][2]int{{1, 0}, {-1, 0}, {0, 1}, {0, -1}}

	for r := 0; r < rowCount; r++ {
		for c := 0; c < colCount; c++ {
			if !grid[r][c] || visited[r][c] {
				continue
			}

			// Flood fill
			queue := [][2]int{{r, c}}
			visited[r][c] = true
			rowMin, rowMax := r, r
			colMin, colMax := c, c

			for len(queue) > 0 {
				cell := queue[0]
				queue = queue[1:]
				cr, cc := cell[0], cell[1]

				for _, d := range dirs {
					nr, nc := cr+d[0], cc+d[1]
					if nr >= 0 && nr < rowCount && nc >= 0 && nc < colCount &&
						grid[nr][nc] && !visited[nr][nc] {
						visited[nr][nc] = true
						queue = append(queue, [2]int{nr, nc})

						if nr < rowMin {
							rowMin = nr
						}
						if nr > rowMax {
							rowMax = nr
						}
						if nc < colMin {
							colMin = nc
						}
						if nc > colMax {
							colMax = nc
						}
					}
				}
			}

			// 构造 Excel 坐标范围
			startCell, _ := excelize.CoordinatesToCellName(colMin+1, rowMin+1)
			endCell, _ := excelize.CoordinatesToCellName(colMax+1, rowMax+1)
			dataRange := fmt.Sprintf("%s:%s", startCell, endCell)

			regions = append(regions, Rect{
				RowStartIdx: rowMin,
				RowEndIdx:   rowMax,
				ColStartIdx: colMin,
				ColEndIdx:   colMax,
				DataRange:   dataRange,
			})
		}
	}

	return regions, nil
}

// FindFirstNonMergedRow 从 rowStart 开始逐行检测，返回第一个不包含合并单元格的行号。
// 如果所有行都在合并区域中，则返回 rowEnd+1。
func FindFirstNonMergedRow(merges []excelize.MergeCell, rowStartIdx, rowEndIdx, colStartIdx, colEndIdx int) int {

	if len(merges) == 0 {
		return rowStartIdx
	}

	type mergeArea struct {
		rowStart, rowEnd int
		colStart, colEnd int
	}

	areas := make([]mergeArea, 0, len(merges))
	for _, m := range merges {
		colS, rowS, _ := excelize.CellNameToCoordinates(m.GetStartAxis())
		colE, rowE, _ := excelize.CellNameToCoordinates(m.GetEndAxis())
		areas = append(areas, mergeArea{
			rowStart: rowS - 1, rowEnd: rowE - 1,
			colStart: colS - 1, colEnd: colE - 1,
		})
	}

	for r := rowStartIdx; r <= rowEndIdx; r++ {
		isMerged := false
		for _, a := range areas {
			if r >= a.rowStart && r <= a.rowEnd &&
				a.colEnd >= colStartIdx && a.colStart <= colEndIdx {
				isMerged = true
				break
			}
		}
		if !isMerged {
			return r
		}
	}
	return rowEndIdx + 1
}

func ParseHeaderLayers(f *excelize.File, sheet string, startRow, firstNonMergedRow, startCol, endCol int) (title string, colHeaders, subColHeaders []string) {
	layerCount := max(0, firstNonMergedRow-startRow)

	// 提前取出可能用到的几行
	rows := [][]string{
		getRowValues(f, sheet, startRow, startCol, endCol),
		getRowValues(f, sheet, startRow+1, startCol, endCol),
		getRowValues(f, sheet, startRow+2, startCol, endCol),
	}

	// 一行都没取到，直接返回空
	if len(rows[0]) == 0 {
		return
	}

	// 用一个 map 定义层次逻辑，优雅又可扩展
	switch {
	case layerCount <= 0:
		colHeaders = rows[0]
	case layerCount == 1:
		title = joinTitle(rows[0])
		colHeaders = rows[1]
	case layerCount >= 2:
		title = joinTitle(rows[0])
		colHeaders = rows[1]
		subColHeaders = rows[2]
	}

	return
}

// 常用于合并单元格标题、表头拼接等。
func joinTitle(cells []string) string {
	if len(cells) == 0 {
		return ""
	}

	parts := make([]string, 0, len(cells))
	seen := make(map[string]struct{}, len(cells))

	for _, raw := range cells {
		if val := strings.TrimSpace(raw); val != "" {
			if _, exists := seen[val]; !exists {
				seen[val] = struct{}{}
				parts = append(parts, val)
			}
		}
	}

	return strings.Join(parts, " ")
}

func getRowValues(f *excelize.File, sheet string, rowIdx, startCol, endCol int) []string {
	if f == nil || rowIdx < 0 || startCol > endCol {
		return nil
	}

	rowVals := make([]string, 0, endCol-startCol+1)
	for c := startCol; c <= endCol; c++ {
		cellName, _ := excelize.CoordinatesToCellName(c+1, rowIdx+1)
		val, _ := f.GetCellValue(sheet, cellName)
		val = strings.TrimSpace(val)
		// rowVals = append(rowVals, cellName+":"+val)
		rowVals = append(rowVals, val)
	}
	return rowVals
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}

func resolveProjectPath(relPath string) string {
	wd, err := os.Getwd()
	if err != nil {
		return ""
	}

	fullPath := filepath.Join(wd, relPath)
	return fullPath
}
