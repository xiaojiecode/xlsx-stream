package excel

import (
	"github.com/xuri/excelize/v2"
)

// Style 封装 Excel 单元格样式，支持直接使用 excelize.Style
type Style struct {
	ID    int             // excelize 内部生成的 style ID
	Excel *excelize.Style // 原始 excelize.Style
}

// NewStyle 在指定 excelize.File 中创建样式
func NewStyle(f *excelize.File, s *excelize.Style) (*Style, error) {
	id, err := f.NewStyle(s)
	if err != nil {
		return nil, err
	}
	return &Style{
		ID:    id,
		Excel: s,
	}, nil
}

// Styles 存放常用样式
type Styles struct {
	Title     *Style
	Header    *Style
	Normal    *Style
	Number    *Style
	Highlight *Style
	ErrorRow  *Style
	Total     *Style
}

// NewStyles 初始化默认样式
func NewStyles(f *excelize.File) (*Styles, error) {
	title, _ := NewStyle(f, &excelize.Style{
		Font:      &excelize.Font{Bold: true, Size: 16},
		Alignment: &excelize.Alignment{Horizontal: "center"},
	})
	header, _ := NewStyle(f, &excelize.Style{
		Font:      &excelize.Font{Bold: true},
		Alignment: &excelize.Alignment{Horizontal: "center"},
	})
	normal, _ := NewStyle(f, &excelize.Style{
		Alignment: &excelize.Alignment{Horizontal: "left"},
	})
	number, _ := NewStyle(f, &excelize.Style{
		NumFmt:    2,
		Alignment: &excelize.Alignment{Horizontal: "right"},
	})
	return &Styles{
		Title:  title,
		Header: header,
		Normal: normal,
		Number: number,
	}, nil
}
