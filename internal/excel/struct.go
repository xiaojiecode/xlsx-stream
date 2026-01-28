package excel

import (
	"fmt"
	"reflect"
	"strconv"
	"strings"
)

// FieldInfo 保存结构体字段在 Excel 导出中的元信息
type FieldInfo struct {
	Header    string       // 列头名称
	Index     []int        // reflect 索引路径
	Kind      reflect.Kind // 字段类型
	Size      int          // 可选截断长度
	Format    string       // 可选数字格式化字符串
	OmitEmpty bool         // 是否 omitempty
	StyleID   int          // 基于Format生成的样式ID
}

// ExcelTag 封装 tag 信息
type ExcelTag struct {
	Header    string
	Size      int
	Format    string
	OmitEmpty bool
}

// parseExcelTag 解析 tag 返回结构体
func parseExcelTag(tag string) ExcelTag {
	var et ExcelTag
	if tag == "" {
		return et
	}

	parts := strings.Split(tag, ",")
	if len(parts) > 0 {
		et.Header = parts[0]
	}
	for _, p := range parts[1:] {
		switch {
		case strings.HasPrefix(p, "size="):
			et.Size, _ = strconv.Atoi(strings.TrimPrefix(p, "size="))
		case strings.HasPrefix(p, "format="):
			et.Format = strings.TrimPrefix(p, "format=")
		case p == "omitempty":
			et.OmitEmpty = true
		}
	}
	return et
}

// parseStructFields 解析结构体类型，生成 FieldInfo 列表
func parseStructFields(t reflect.Type) ([]FieldInfo, error) {
	if t.Kind() == reflect.Pointer {
		t = t.Elem()
	}
	if t.Kind() != reflect.Struct {
		return nil, fmt.Errorf("期望 struct 类型，但 got %s", t.Kind())
	}

	var res []FieldInfo
	var walk func(rt reflect.Type, baseIndex []int)
	walk = func(rt reflect.Type, baseIndex []int) {
		for i := 0; i < rt.NumField(); i++ {
			f := rt.Field(i)
			if f.PkgPath != "" && !f.Anonymous {
				continue
			}

			tag := parseExcelTag(f.Tag.Get("excel"))
			header := tag.Header
			if header == "" {
				header = f.Name
			}

			if f.Anonymous && f.Type.Kind() == reflect.Struct {
				newBase := append([]int{}, baseIndex...)
				newBase = append(newBase, f.Index...)
				walk(f.Type, newBase)
				continue
			}

			idxPath := append([]int{}, baseIndex...)
			idxPath = append(idxPath, f.Index...)

			res = append(res, FieldInfo{
				Header:    header,
				Index:     idxPath,
				Kind:      f.Type.Kind(),
				Size:      tag.Size,
				Format:    tag.Format,
				OmitEmpty: tag.OmitEmpty,
			})
		}
	}
	walk(t, []int{})
	return res, nil
}

// buildHeaderRow 根据 FieldInfo 生成表头行
func buildHeaderRow(fields []FieldInfo) []interface{} {
	row := make([]interface{}, 0, len(fields))
	for _, fi := range fields {
		if fi.Header == "_" {
			row = append(row, nil)
		} else {
			row = append(row, fi.Header)
		}
	}
	return row
}

// buildDataRow 根据 FieldInfo 和结构体值生成数据行
func buildDataRow(v reflect.Value, fields []FieldInfo) []interface{} {
	if v.Kind() == reflect.Pointer {
		if v.IsNil() {
			return nil
		}
		v = v.Elem()
	}

	row := make([]interface{}, 0, len(fields))
	for _, fi := range fields {
		if fi.Header == "_" {
			row = append(row, nil)
			continue
		}

		val, ok := safeGetFieldValue(v, fi.Index)
		if !ok || !val.IsValid() {
			row = append(row, nil)
			continue
		}

		// omitempty 处理
		if fi.OmitEmpty {
			empty := false
			switch val.Kind() {
			case reflect.String:
				empty = val.String() == ""
			case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
				empty = val.Int() == 0
			case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
				empty = val.Uint() == 0
			case reflect.Float32, reflect.Float64:
				empty = val.Float() == 0
			case reflect.Bool:
				empty = !val.Bool()
			}
			if empty {
				row = append(row, nil)
				continue
			}
		}

		var cellVal interface{}
		switch val.Kind() {
		case reflect.String:
			cellVal = val.String()
			if fi.Size > 0 && len(cellVal.(string)) > fi.Size {
				cellVal = cellVal.(string)[:fi.Size]
			}
		case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
			cellVal = val.Int()
		case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
			cellVal = val.Uint()
		case reflect.Float32, reflect.Float64:
			cellVal = val.Float()
		case reflect.Bool:
			cellVal = val.Bool()
		default:
			cellVal = val.Interface()
		}

		row = append(row, cellVal)
	}
	return row
}

// safeGetFieldValue 安全获取字段值
func safeGetFieldValue(v reflect.Value, index []int) (reflect.Value, bool) {
	cur := v
	for _, idx := range index {
		for cur.Kind() == reflect.Pointer {
			if cur.IsNil() {
				return reflect.Value{}, false
			}
			cur = cur.Elem()
		}
		if cur.Kind() != reflect.Struct {
			return reflect.Value{}, false
		}
		cur = cur.Field(idx)
	}
	return cur, true
}
