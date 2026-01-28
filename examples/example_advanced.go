package main

import (
	"context"
	"fmt"
	"io"
	"os"
	"time"
	"xlsx-stream/internal/excel"
)

// MockOSSClient 模拟的OSS客户端
type MockOSSClient struct{}

// PutObject 模拟上传文件
func (m *MockOSSClient) PutObject(ctx context.Context, bucketName, objectKey string, file *os.File) error {
	// 模拟上传成功
	fmt.Printf("模拟上传文件到OSS: bucket=%s, key=%s\n", bucketName, objectKey)
	return nil
}

// Employee 员工数据结构
type Employee struct {
	ID       int     `excel:"ID"`
	Name     string  `excel:"Name"`
	Age      int     `excel:"Age,format=0"`
	Salary   float64 `excel:"Salary,format=0.00"`
	HireDate string  `excel:"HireDate"`
}

func main() {
	fmt.Println("Excel Stream 高级示例")
	fmt.Println("=====================")
	fmt.Println()

	// 示例1：百万行导出（使用多Sheet）
	example1_MillionRowsExport()
	fmt.Println()

	// 示例2：临时文件生成 + OSS上传（推荐方案）
	example2_TempFileAndOSS()
	fmt.Println()

	// 示例3：io.Pipe + OSS上传（高级方案）
	example3_PipeAndOSS()
	fmt.Println()

	// 示例4：流式写入结构体切片
	example4_StreamWriteStructs()
	fmt.Println()

	fmt.Println("示例执行完成！")
}

// 示例1：百万行导出（使用多Sheet）
func example1_MillionRowsExport() {
	fmt.Println("示例1：百万行导出（使用多Sheet）")

	// 创建Excel文件
	file, _ := excel.NewFile()

	// 创建多Sheet写入器，每Sheet最多500000行
	msw := excel.NewMultiSheetWriter(file, "Employee", 500000, 1000)

	// 启动写入器
	if err := msw.Start(); err != nil {
		fmt.Printf("启动多Sheet写入器失败: %v\n", err)
		return
	}

	// 生成100万行数据
	totalRows := 1000000
	batchSize := 10000

	fmt.Printf("开始生成%d行数据...\n", totalRows)
	startTime := time.Now()

	for i := 1; i <= totalRows; i++ {
		employee := Employee{
			ID:       i,
			Name:     fmt.Sprintf("员工%d", i),
			Age:      20 + (i % 30),
			Salary:   5000.0 + float64(i%5000),
			HireDate: time.Now().AddDate(-i%10, 0, 0).Format("2006-01-02"),
		}

		if err := msw.Write(employee); err != nil {
			fmt.Printf("写入数据失败: %v\n", err)
			return
		}

		// 每生成10000行数据，打印一次进度
		if i%batchSize == 0 {
			fmt.Printf("已生成 %d 行数据\n", i)
		}
	}

	// 关闭写入器
	if err := msw.Close(); err != nil {
		fmt.Printf("关闭多Sheet写入器失败: %v\n", err)
		return
	}

	// 保存文件
	filename := fmt.Sprintf("million_rows_%s.xlsx", time.Now().Format("20060102_150405"))
	if err := file.XL.SaveAs(filename); err != nil {
		fmt.Printf("保存文件失败: %v\n", err)
		return
	}

	elapsed := time.Since(startTime)
	fmt.Printf("✓ 百万行导出完成，文件已保存为: %s\n", filename)
	fmt.Printf("  耗时: %v\n", elapsed)
	fmt.Printf("  平均速度: %.2f 行/秒\n", float64(totalRows)/elapsed.Seconds())
}

// 示例2：临时文件生成 + OSS上传（推荐方案）
func example2_TempFileAndOSS() {
	fmt.Println("示例2：临时文件生成 + OSS上传（推荐方案）")

	// 创建模拟的OSS客户端
	ossClient := &MockOSSClient{}

	// 创建上传器
	uploader := excel.NewUploader(ossClient, "test-bucket")

	// 创建临时文件
	tempFile, err := uploader.CreateTempFile("export")
	if err != nil {
		fmt.Printf("创建临时文件失败: %v\n", err)
		return
	}

	fmt.Printf("创建临时文件成功: %s\n", tempFile)

	// 创建Excel文件
	file, _ := excel.NewFile()

	// 创建流式写入器，设置flush间隔为1000行
	sw := excel.NewStreamWriter(file, "Sheet1", 1000)
	sw.WithFlushInterval(1000).WithTempFile(tempFile)

	// 启动写入器
	if err := sw.Start(); err != nil {
		fmt.Printf("启动流式写入器失败: %v\n", err)
		return
	}

	// 生成10000行数据
	dataChan := make(chan interface{}, 1000)

	// 启动goroutine生成数据
	go func() {
		defer close(dataChan)
		for i := 1; i <= 10000; i++ {
			employee := Employee{
				ID:       i,
				Name:     fmt.Sprintf("员工%d", i),
				Age:      20 + (i % 30),
				Salary:   5000.0 + float64(i%5000),
				HireDate: time.Now().AddDate(-i%10, 0, 0).Format("2006-01-02"),
			}
			dataChan <- employee
		}
	}()

	// 从channel读取数据并写入
	for data := range dataChan {
		if err := sw.Write(data); err != nil {
			fmt.Printf("写入数据失败: %v\n", err)
			return
		}
	}

	// 关闭写入器
	if err := sw.Close(); err != nil {
		fmt.Printf("关闭流式写入器失败: %v\n", err)
		return
	}

	// 上传到OSS
	objectKey := fmt.Sprintf("exports/export_%s.xlsx", time.Now().Format("20060102_150405"))
	if err := uploader.UploadExcel(context.Background(), tempFile, objectKey); err != nil {
		fmt.Printf("上传文件到OSS失败: %v\n", err)
		return
	}

	fmt.Println("✓ 临时文件生成 + OSS上传完成")
	fmt.Println("  该方案是Admin后端的推荐方案，实现简单，稳定可靠")
}

// 示例3：io.Pipe + OSS上传（高级方案）
func example3_PipeAndOSS() {
	fmt.Println("示例3：io.Pipe + OSS上传（高级方案）")

	// 创建Excel文件
	file, _ := excel.NewFile()

	// 创建管道写入器
	pw := excel.NewPipeWriter(file, "Sheet1", 1000)

	// 生成10000行数据
	dataChan := make(chan interface{}, 1000)

	// 启动goroutine生成数据
	go func() {
		defer close(dataChan)
		for i := 1; i <= 10000; i++ {
			employee := Employee{
				ID:       i,
				Name:     fmt.Sprintf("员工%d", i),
				Age:      20 + (i % 30),
				Salary:   5000.0 + float64(i%5000),
				HireDate: time.Now().AddDate(-i%10, 0, 0).Format("2006-01-02"),
			}
			dataChan <- employee
		}
	}()

	// 写入数据到管道
	reader, err := pw.WriteToPipe(dataChan)
	if err != nil {
		fmt.Printf("写入数据到管道失败: %v\n", err)
		return
	}

	// 注意：这里需要根据实际的OSS客户端来实现
	// 有些OSS客户端可能直接支持从io.Reader上传
	// 由于我们的示例使用的是模拟的OSS客户端，这里我们使用临时文件来模拟

	// 创建临时文件
	tempFile, err := os.CreateTemp("", "pipe_*.xlsx")
	if err != nil {
		fmt.Printf("创建临时文件失败: %v\n", err)
		return
	}
	tempFileName := tempFile.Name()
	defer os.Remove(tempFileName)
	defer tempFile.Close()

	// 将管道数据复制到临时文件
	_, err = io.Copy(tempFile, reader)
	if err != nil {
		fmt.Printf("复制管道数据到临时文件失败: %v\n", err)
		return
	}

	// 重新打开临时文件
	tempFile, err = os.Open(tempFileName)
	if err != nil {
		fmt.Printf("打开临时文件失败: %v\n", err)
		return
	}
	defer tempFile.Close()

	// 上传到OSS
	ossClient := &MockOSSClient{}
	objectKey := fmt.Sprintf("exports/pipe_export_%s.xlsx", time.Now().Format("20060102_150405"))
	if err := ossClient.PutObject(context.Background(), "test-bucket", objectKey, tempFile); err != nil {
		fmt.Printf("上传文件到OSS失败: %v\n", err)
		return
	}

	fmt.Println("✓ io.Pipe + OSS上传完成")
	fmt.Println("  该方案避免了临时文件，但实现复杂，适合对磁盘IO敏感的场景")
}

// 示例4：流式写入结构体切片
func example4_StreamWriteStructs() {
	fmt.Println("示例4：流式写入结构体切片")

	// 创建Excel文件
	file, _ := excel.NewFile()

	// 生成10000个员工数据
	employees := make([]Employee, 10000)
	for i := 0; i < 10000; i++ {
		employees[i] = Employee{
			ID:       i + 1,
			Name:     fmt.Sprintf("员工%d", i+1),
			Age:      20 + ((i + 1) % 30),
			Salary:   5000.0 + float64((i+1)%5000),
			HireDate: time.Now().AddDate(-((i + 1) % 10), 0, 0).Format("2006-01-02"),
		}
	}

	// 创建channel
	dataChan := make(chan interface{}, 1000)

	// 启动goroutine发送数据
	go func() {
		defer close(dataChan)
		for _, employee := range employees {
			dataChan <- employee
		}
	}()

	// 使用流式写入
	if err := file.WriteStructsByChan("Sheet1", dataChan, 1000); err != nil {
		fmt.Printf("流式写入结构体切片失败: %v\n", err)
		return
	}

	// 保存文件
	filename := fmt.Sprintf("structs_export_%s.xlsx", time.Now().Format("20060102_150405"))
	if err := file.XL.SaveAs(filename); err != nil {
		fmt.Printf("保存文件失败: %v\n", err)
		return
	}

	fmt.Printf("✓ 流式写入结构体切片完成，文件已保存为: %s\n", filename)
	fmt.Printf("  成功写入 %d 条员工数据\n", len(employees))
}
