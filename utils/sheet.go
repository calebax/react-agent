package utils

import (
	"fmt"
	"path/filepath"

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
	Title         string     `json:"title"`         // 子表标题（来自合并单元格）
	DataRange     string     `json:"dataRange"`     // 数据区域范围，如"A1:C10"
	ColumnHeaders []string   `json:"columnHeaders"` // 列头
	RowHeaders    []string   `json:"rowHeaders"`    // 行头
	Data          [][]string `json:"data"`          // 实际数据
	StartRowIdx   int        `json:"startRowIdx"`
	EndRowIdx     int        `json:"endRowIdx"`
	StartColIdx   int        `json:"startColIdx"`
	EndColIdx     int        `json:"endColIdx"`
}

// GetFileInfo 根据传递xlsx文件的路径，返回文件名，总sheet数，每个sheet的名称，总行数，总列数
func GetFileInfo(filePath string) (*FileInfo, error) {
	// 打开Excel文件
	f, err := excelize.OpenFile(filePath)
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

// GetSheetSubTables 根据传入的文件路径，以及sheet下标，获取其中每个子表的数据区域
func GetSheetSubTables(filePath string, sheetIndex int) ([]SubTable, error) {
	// 打开Excel文件
	f, err := excelize.OpenFile(filePath)
	if err != nil {
		return nil, fmt.Errorf("打开文件失败: %v", err)
	}
	defer f.Close()

	// 工作表名称
	sheetNames := f.GetSheetList()
	if sheetIndex < 0 || sheetIndex >= len(sheetNames) {
		return nil, fmt.Errorf("sheet索引超出范围: %d", sheetIndex)
	}
	sheetName := sheetNames[sheetIndex]

	// 获取合并单元格信息
	// mergedCells, err := f.GetMergeCells(sheetName)
	// if err != nil {
	// 	mergedCells = []excelize.MergeCell{} // 如果获取失败，使用空切片
	// }

	sheetRects, err := DetectSubTables(f, sheetName)
	if err != nil {
		return nil, err
	}

	subTables := make([]SubTable, 0, len(sheetRects))
	for _, rect := range sheetRects {
		subTables = append(subTables, SubTable{
			DataRange:   rect.DataRange,
			StartRowIdx: rect.RowStartIdx,
			EndRowIdx:   rect.RowEndIdx,
			StartColIdx: rect.ColStartIdx,
			EndColIdx:   rect.ColEndIdx,
		})
	}

	return subTables, nil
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
