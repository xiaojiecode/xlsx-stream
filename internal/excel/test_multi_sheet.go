package excel

import (
	"context"
	"os"
	"testing"
)

// TestMultiSheetWriter 测试多Sheet写入器
func TestMultiSheetWriter(t *testing.T) {
	// 创建Excel文件
	f, err := NewFile()
	if err != nil {
		t.Fatalf("创建Excel文件失败: %v", err)
	}

	// 创建多Sheet写入器，每Sheet最多1000行
	msw := NewMultiSheetWriter(f, "Sheet", 1000, 100)

	// 启动写入器
	if err := msw.Start(); err != nil {
		t.Fatalf("启动多Sheet写入器失败: %v", err)
	}

	// 写入10000行数据
	for i := 1; i <= 10000; i++ {
		data := struct {
			ID   int    `excel:"ID"`
			Name string `excel:"Name"`
		}{
			ID:   i,
			Name: "测试数据",
		}

		if err := msw.Write(data); err != nil {
			t.Fatalf("写入数据失败: %v", err)
		}
	}

	// 关闭写入器
	if err := msw.Close(); err != nil {
		t.Fatalf("关闭多Sheet写入器失败: %v", err)
	}

	// 验证Sheet数量
	sheetCount := len(f.XL.GetSheetMap())
	if sheetCount != 10 {
		t.Fatalf("期望Sheet数量为10，实际为%d", sheetCount)
	}

	t.Logf("多Sheet写入测试成功，创建了%d个Sheet", sheetCount)
}

// TestStreamWriterWithFlush 测试带flush功能的流式写入器
func TestStreamWriterWithFlush(t *testing.T) {
	// 创建Excel文件
	f, err := NewFile()
	if err != nil {
		t.Fatalf("创建Excel文件失败: %v", err)
	}

	// 创建流式写入器，设置flush间隔为100行
	sw := NewStreamWriter(f, "Sheet1", 100)
	sw.WithFlushInterval(100)

	// 启动写入器
	if err := sw.Start(); err != nil {
		t.Fatalf("启动流式写入器失败: %v", err)
	}

	// 写入1000行数据
	for i := 1; i <= 1000; i++ {
		data := struct {
			ID   int    `excel:"ID"`
			Name string `excel:"Name"`
		}{
			ID:   i,
			Name: "测试数据",
		}

		if err := sw.Write(data); err != nil {
			t.Fatalf("写入数据失败: %v", err)
		}
	}

	// 关闭写入器
	if err := sw.Close(); err != nil {
		t.Fatalf("关闭流式写入器失败: %v", err)
	}

	t.Logf("带flush功能的流式写入测试成功")
}

// TestUploader 测试文件上传器
func TestUploader(t *testing.T) {
	// 创建模拟的OSS客户端
	mockOSSClient := &MockOSSClient{}

	// 创建上传器
	uploader := NewUploader(mockOSSClient, "test-bucket")

	// 创建临时文件
	tempFile, err := uploader.CreateTempFile("test")
	if err != nil {
		t.Fatalf("创建临时文件失败: %v", err)
	}

	t.Logf("创建临时文件成功: %s", tempFile)

	// 清理临时文件
	if err := uploader.CleanupTempFile(tempFile); err != nil {
		t.Fatalf("清理临时文件失败: %v", err)
	}

	t.Logf("临时文件清理成功")
}

// MockOSSClient 模拟的OSS客户端
type MockOSSClient struct{}

// PutObject 模拟上传文件
func (m *MockOSSClient) PutObject(ctx context.Context, bucketName, objectKey string, file *os.File) error {
	// 模拟上传成功
	return nil
}
