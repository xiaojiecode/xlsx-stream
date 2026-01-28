package excel

import (
	"fmt"
)

// MultiSheetWriter 多Sheet写入器
type MultiSheetWriter struct {
	file            *File
	sheetPrefix     string
	maxRowsPerSheet int
	bufferSize      int
	flushInterval   int
	tempFile        string
	sheetCount      int
	currentWriter   *StreamWriter
	currentRowCount int
	fields          []FieldInfo
}

// NewMultiSheetWriter 创建多Sheet写入器
func NewMultiSheetWriter(file *File, sheetPrefix string, maxRowsPerSheet, bufferSize int) *MultiSheetWriter {
	if maxRowsPerSheet <= 0 {
		maxRowsPerSheet = 500000 // 默认每Sheet最多500000行
	}

	if bufferSize <= 0 {
		bufferSize = 100
	}

	return &MultiSheetWriter{
		file:            file,
		sheetPrefix:     sheetPrefix,
		maxRowsPerSheet: maxRowsPerSheet,
		bufferSize:      bufferSize,
		flushInterval:   1000, // 默认每1000行flush一次
		sheetCount:      0,
		currentRowCount: 0,
	}
}

// WithFlushInterval 设置flush间隔
func (msw *MultiSheetWriter) WithFlushInterval(interval int) *MultiSheetWriter {
	if interval > 0 {
		msw.flushInterval = interval
	}
	return msw
}

// WithTempFile 设置临时文件
func (msw *MultiSheetWriter) WithTempFile(tempFile string) *MultiSheetWriter {
	msw.tempFile = tempFile
	return msw
}

// Start 启动多Sheet写入器
func (msw *MultiSheetWriter) Start() error {
	// 创建第一个Sheet
	return msw.createNewSheet()
}

// Write 写入数据
func (msw *MultiSheetWriter) Write(data interface{}) error {
	// 检查是否需要创建新的Sheet
	if msw.currentWriter == nil || msw.currentRowCount >= msw.maxRowsPerSheet {
		// 关闭当前Sheet的写入器
		if msw.currentWriter != nil {
			if err := msw.currentWriter.Close(); err != nil {
				return err
			}
		}

		// 创建新的Sheet
		if err := msw.createNewSheet(); err != nil {
			return err
		}
	}

	// 写入数据
	if err := msw.currentWriter.Write(data); err != nil {
		return err
	}

	// 增加当前行计数
	msw.currentRowCount++

	return nil
}

// Close 关闭多Sheet写入器
func (msw *MultiSheetWriter) Close() error {
	// 关闭当前Sheet的写入器
	if msw.currentWriter != nil {
		if err := msw.currentWriter.Close(); err != nil {
			return err
		}
	}

	return nil
}

// createNewSheet 创建新的Sheet
func (msw *MultiSheetWriter) createNewSheet() error {
	// 增加Sheet计数
	msw.sheetCount++

	// 创建Sheet名称
	sheetName := fmt.Sprintf("%s%d", msw.sheetPrefix, msw.sheetCount)

	// 创建新的Sheet
	if err := msw.file.CreateSheet(sheetName); err != nil {
		return err
	}

	// 创建新的StreamWriter
	writer := NewStreamWriter(msw.file, sheetName, msw.bufferSize)
	writer.WithFlushInterval(msw.flushInterval)
	writer.WithTempFile(msw.tempFile)

	// 启动StreamWriter
	if err := writer.Start(); err != nil {
		return err
	}

	// 更新当前写入器和行计数
	msw.currentWriter = writer
	msw.currentRowCount = 0

	return nil
}

// WriteStructsByChanWithMultiSheet 通过channel批量写入结构体数据，自动分Sheet
func (f *File) WriteStructsByChanWithMultiSheet(sheetPrefix string, dataChan chan interface{}, maxRowsPerSheet, bufferSize int) error {
	writer := NewMultiSheetWriter(f, sheetPrefix, maxRowsPerSheet, bufferSize)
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
