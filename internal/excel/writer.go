package excel

import (
	"fmt"
	"reflect"
	"sync"

	"github.com/xuri/excelize/v2"
)

// StreamWriter 流式写入器
type StreamWriter struct {
	file            *File
	bufferSize      int
	flushInterval   int // 每N行flush一次
	dataChan        chan interface{}
	errorChan       chan error
	doneChan        chan struct{}
	wg              sync.WaitGroup
	fields          []FieldInfo
	sheetName       string
	rowCount        int
	isHeaderWritten bool
	tempFile        string // 临时文件路径
}

// NewStreamWriter 创建流式写入器
func NewStreamWriter(file *File, sheetName string, bufferSize int) *StreamWriter {
	if bufferSize <= 0 {
		bufferSize = 100
	}

	return &StreamWriter{
		file:          file,
		bufferSize:    bufferSize,
		flushInterval: 1000, // 默认每1000行flush一次
		dataChan:      make(chan interface{}, bufferSize),
		errorChan:     make(chan error, 1),
		doneChan:      make(chan struct{}),
		sheetName:     sheetName,
		rowCount:      0,
	}
}

// WithFlushInterval 设置flush间隔
func (sw *StreamWriter) WithFlushInterval(interval int) *StreamWriter {
	if interval > 0 {
		sw.flushInterval = interval
	}
	return sw
}

// WithTempFile 设置临时文件路径
func (sw *StreamWriter) WithTempFile(tempFile string) *StreamWriter {
	sw.tempFile = tempFile
	return sw
}

// Start 启动流式写入器
func (sw *StreamWriter) Start() error {
	// 设置活动sheet
	if err := sw.file.SetActiveSheet(sw.sheetName); err != nil {
		return err
	}

	// 启动写入goroutine
	sw.wg.Add(1)
	go sw.writeLoop()

	return nil
}

// Write 写入数据到channel
func (sw *StreamWriter) Write(data interface{}) error {
	select {
	case sw.dataChan <- data:
		return nil
	case err := <-sw.errorChan:
		return err
	case <-sw.doneChan:
		return fmt.Errorf("stream writer is closed")
	}
}

// Close 关闭流式写入器
func (sw *StreamWriter) Close() error {
	close(sw.dataChan)
	sw.wg.Wait()
	close(sw.doneChan)

	// 应用自动列宽
	if err := sw.file.applyAutoColWidth(); err != nil {
		return err
	}

	// 最后一次flush
	if err := sw.flush(); err != nil {
		return err
	}

	// 检查是否有错误
	select {
	case err := <-sw.errorChan:
		return err
	default:
		return nil
	}
}

// writeLoop 写入循环
func (sw *StreamWriter) writeLoop() {
	defer sw.wg.Done()

	for data := range sw.dataChan {
		if err := sw.processData(data); err != nil {
			select {
			case sw.errorChan <- err:
			default:
			}
			return
		}
	}
}

// processData 处理数据
func (sw *StreamWriter) processData(data interface{}) error {
	// 第一次写入时解析字段信息并写入表头
	if sw.fields == nil {
		rv := reflect.ValueOf(data)
		et := rv.Type()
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
				style, err := NewStyle(sw.file.XL, &excelize.Style{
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

		sw.fields = fields

		// 写入表头
		if !sw.isHeaderWritten {
			if err := sw.writeHeader(); err != nil {
				return err
			}
			sw.isHeaderWritten = true
		}
	}

	// 写入数据行
	sw.rowCount++
	row := buildDataRow(reflect.ValueOf(data), sw.fields)
	for ci, val := range row {
		cell, _ := excelize.CoordinatesToCellName(ci+1, sw.rowCount+1) // +1 因为表头占了第一行
		// 使用字段的StyleID，如果没有则使用Normal样式
		styleID := sw.file.Styles.Normal.ID
		if ci < len(sw.fields) && sw.fields[ci].StyleID > 0 {
			styleID = sw.fields[ci].StyleID
		}
		if err := sw.file.SetCell(cell, val, styleID); err != nil {
			return err
		}
	}

	// 检查是否需要flush
	if sw.flushInterval > 0 && sw.rowCount%sw.flushInterval == 0 {
		if err := sw.flush(); err != nil {
			return err
		}
	}

	return nil
}

// flush 刷新数据到临时文件
func (sw *StreamWriter) flush() error {
	if sw.tempFile == "" {
		return nil
	}

	// 保存到临时文件
	if err := sw.file.XL.SaveAs(sw.tempFile); err != nil {
		return err
	}

	return nil
}

// writeHeader 写入表头
func (sw *StreamWriter) writeHeader() error {
	headerRow := buildHeaderRow(sw.fields)
	for ci, val := range headerRow {
		if val == nil {
			continue
		}
		cell, _ := excelize.CoordinatesToCellName(ci+1, 1)
		styleID := 0
		if sw.file.Styles != nil && sw.file.Styles.Header != nil {
			styleID = sw.file.Styles.Header.ID
		}
		if err := sw.file.SetCell(cell, val, styleID); err != nil {
			return err
		}
	}
	return nil
}

// WriteStructsByChan 通过channel批量写入结构体数据
func (f *File) WriteStructsByChan(sheet string, dataChan chan interface{}, bufferSize int) error {
	writer := NewStreamWriter(f, sheet, bufferSize)
	if err := writer.Start(); err != nil {
		return err
	}

	// 从channel读取数据并写入
	for data := range dataChan {
		if err := writer.Write(data); err != nil {
			return err
		}
	}

	return writer.Close()
}
