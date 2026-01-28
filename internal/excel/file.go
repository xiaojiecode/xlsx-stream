package excel

import (
	"fmt"
	"reflect"

	"github.com/xuri/excelize/v2"
)

// ----------------------------- File -----------------------------

// File 封装 excelize.File，提供结构体写入、Sheet 管理、列宽自动计算等功能
type File struct {
	XL          *excelize.File // excelize 文件对象
	Styles      *Styles        // 常用样式集合
	ActiveSheet string         // 当前操作的 sheet 名称
	colMaxLen   map[int]int    // 每列最大字符长度，用于自动列宽
}

// NewFile 创建 File 对象，并初始化默认样式
func NewFile() (*File, error) {
	f := excelize.NewFile()
	styles, err := NewStyles(f)
	if err != nil {
		return nil, err
	}
	active := f.GetSheetName(f.GetActiveSheetIndex())
	return &File{
		XL:          f,
		Styles:      styles,
		ActiveSheet: active,
		colMaxLen:   map[int]int{},
	}, nil
}

// SetActiveSheet 切换或新建 Sheet
func (f *File) SetActiveSheet(name string) error {
	if name == "" {
		return fmt.Errorf("sheet 名称为空")
	}
	idx, err := f.XL.GetSheetIndex(name)
	if err == nil && idx != -1 {
		f.XL.SetActiveSheet(idx)
		f.ActiveSheet = name
		return nil
	}
	idx, err = f.XL.NewSheet(name)
	if err != nil {
		return err
	}
	f.XL.SetActiveSheet(idx)
	f.ActiveSheet = name
	return nil
}

// Close 关闭 excel 文件
func (f *File) Close() error {
	return f.XL.Close()
}

// CreateSheet 创建新的sheet
func (f *File) CreateSheet(sheet string) error {
	if sheet == "" {
		return fmt.Errorf("sheet 名称为空")
	}

	// 检查sheet是否存在
	idx, err := f.XL.GetSheetIndex(sheet)
	if err == nil && idx != -1 {
		// sheet已存在，不需要创建
		return nil
	}

	// 创建sheet
	_, err = f.XL.NewSheet(sheet)
	if err != nil {
		return err
	}

	return nil
}

func (f *File) SetCell(cell string, value interface{}, styleID int) error {
	if f.ActiveSheet == "" {
		return fmt.Errorf("active sheet 未设置")
	}

	// 写入值
	if err := f.XL.SetCellValue(f.ActiveSheet, cell, value); err != nil {
		return err
	}

	// 应用样式
	if styleID > 0 {
		if err := f.XL.SetCellStyle(f.ActiveSheet, cell, cell, styleID); err != nil {
			return err
		}
	}

	// 记录列宽
	col, _, err := excelize.CellNameToCoordinates(cell)
	if err != nil {
		return nil
	}

	if s, ok := value.(string); ok && s != "" {
		l := estimateWidth(s)
		if prev, ok := f.colMaxLen[col-1]; !ok || l > prev {
			f.colMaxLen[col-1] = l
		}
	}

	return nil
}

func (f *File) applyAutoColWidth() error {
	const maxWidth = 50
	for colIdx, maxLen := range f.colMaxLen {
		if maxLen <= 0 {
			continue
		}
		width := float64(maxLen)*1.1 + 2
		if width > maxWidth {
			width = maxWidth
		}
		colName := colIndexToName(colIdx)
		if err := f.XL.SetColWidth(f.ActiveSheet, colName, colName, width); err != nil {
			return err
		}
	}
	return nil
}

// WriteStructs 写入结构体切片数据
func (f *File) WriteStructs(sheet string, data interface{}) error {
	rv := reflect.ValueOf(data)
	if rv.Kind() != reflect.Slice || rv.Len() == 0 {
		return nil
	}

	elem := rv.Index(0)
	et := elem.Type()
	if et.Kind() == reflect.Pointer {
		et = et.Elem()
	}

	fields, err := parseStructFields(et)
	if err != nil {
		return err
	}

	// 为带有Format的字段创建样式
	for i := range fields {
		if fields[i].Format != "" {
			// 创建基于Format的样式
			format := fields[i].Format
			style, err := NewStyle(f.XL, &excelize.Style{
				CustomNumFmt: &format,
				Alignment: &excelize.Alignment{
					Horizontal: "right",
				},
			})
			if err == nil {
				fields[i].StyleID = style.ID
			}
		}
	}

	if sheet == "" {
		sheet = f.ActiveSheet
	}
	if err := f.SetActiveSheet(sheet); err != nil {
		return err
	}

	// 写表头
	headerRow := buildHeaderRow(fields)
	for ci, val := range headerRow {
		if val == nil {
			continue
		}
		cell, _ := excelize.CoordinatesToCellName(ci+1, 1)
		styleID := 0
		if f.Styles != nil && f.Styles.Header != nil {
			styleID = f.Styles.Header.ID
		}
		_ = f.SetCell(cell, val, styleID)
	}

	// 写数据
	for ri := 0; ri < rv.Len(); ri++ {
		row := buildDataRow(rv.Index(ri), fields)
		for ci, val := range row {
			cell, _ := excelize.CoordinatesToCellName(ci+1, ri+2)
			// 使用字段的StyleID，如果没有则使用Normal样式
			styleID := f.Styles.Normal.ID
			if ci < len(fields) && fields[ci].StyleID > 0 {
				styleID = fields[ci].StyleID
			}
			_ = f.SetCell(cell, val, styleID)
		}
	}

	return f.applyAutoColWidth()
}
