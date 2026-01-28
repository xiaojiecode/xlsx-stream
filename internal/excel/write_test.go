package excel

import (
	"os"
	"testing"

	"github.com/xuri/excelize/v2"
)

// 测试结构体
type TestData struct {
	Name        string  `excel:"Name"`
	Age         int     `excel:"Age,format=0"`
	Age2        int     `excel:"Age2"`
	Salary      float64 `excel:"Salary,format=0.00"`
	EmptyStr    string  `excel:"EmptyStr,omitempty"`
	Placeholder string  `excel:"_"`
}

func TestWriteStructs(t *testing.T) {
	// 初始化文件
	file, err := NewFile()
	if err != nil {
		t.Fatalf("NewFile failed: %v", err)
	}

	data := []TestData{
		{
			Name:        "Alice",
			Age:         30,
			Salary:      12345.678,
			EmptyStr:    "",
			Placeholder: "should be ignored",
		},
		{
			Name:        "Bob",
			Age:         25,
			Salary:      9876.543,
			EmptyStr:    "NotEmpty",
			Placeholder: "",
		},
	}

	err = file.WriteStructs("Sheet1", data)
	if err != nil {
		t.Fatalf("WriteStructs failed: %v", err)
	}

	// 保存文件到临时路径验证
	tmpFile := "test_write.xlsx"
	if err := file.XL.SaveAs(tmpFile); err != nil {
		t.Fatalf("SaveAs failed: %v", err)
	}
	defer os.Remove(tmpFile)

	// 读取文件验证
	f, err := excelize.OpenFile(tmpFile)
	if err != nil {
		t.Fatalf("OpenFile failed: %v", err)
	}

	// 检查表头
	headers := []string{"Name", "Age", "Age2", "Salary", "EmptyStr"}
	for ci, h := range headers {
		cell, _ := excelize.CoordinatesToCellName(ci+1, 1)
		val, err := f.GetCellValue("Sheet1", cell)
		if err != nil {
			t.Fatalf("GetCellValue failed: %v", err)
		}
		if val != h {
			t.Errorf("Header mismatch: got %s, want %s", val, h)
		}
	}

	// 检查数据行
	tests := []struct {
		row  int
		want []string
	}{
		{2, []string{"Alice", "30", "0", "12345.68", ""}},
		{3, []string{"Bob", "25", "0", "9876.54", "NotEmpty"}},
	}

	for _, tt := range tests {
		for ci, want := range tt.want {
			cell, _ := excelize.CoordinatesToCellName(ci+1, tt.row)
			val, _ := f.GetCellValue("Sheet1", cell)
			if val != want {
				t.Errorf("Row %d, Col %d: got %s, want %s", tt.row, ci+1, val, want)
			}
		}
	}
}

func TestWriteStructsByChan(t *testing.T) {
	// 初始化文件
	file, err := NewFile()
	if err != nil {
		t.Fatalf("NewFile failed: %v", err)
	}

	// 创建数据channel
	dataChan := make(chan interface{}, 10)

	// 启动goroutine发送数据
	go func() {
		dataChan <- TestData{
			Name:        "Alice",
			Age:         30,
			Salary:      12345.678,
			EmptyStr:    "",
			Placeholder: "should be ignored",
		}
		dataChan <- TestData{
			Name:        "Bob",
			Age:         25,
			Salary:      9876.543,
			EmptyStr:    "NotEmpty",
			Placeholder: "",
		}
		close(dataChan)
	}()

	// 使用WriteStructsByChan写入数据
	err = file.WriteStructsByChan("Sheet2", dataChan, 10)
	if err != nil {
		t.Fatalf("WriteStructsByChan failed: %v", err)
	}

	// 保存文件到临时路径验证
	tmpFile := "test_write_chan.xlsx"
	if err := file.XL.SaveAs(tmpFile); err != nil {
		t.Fatalf("SaveAs failed: %v", err)
	}
	defer os.Remove(tmpFile)

	// 读取文件验证
	f, err := excelize.OpenFile(tmpFile)
	if err != nil {
		t.Fatalf("OpenFile failed: %v", err)
	}

	// 检查表头
	headers := []string{"Name", "Age", "Age2", "Salary", "EmptyStr"}
	for ci, h := range headers {
		cell, _ := excelize.CoordinatesToCellName(ci+1, 1)
		val, err := f.GetCellValue("Sheet2", cell)
		if err != nil {
			t.Fatalf("GetCellValue failed: %v", err)
		}
		if val != h {
			t.Errorf("Header mismatch: got %s, want %s", val, h)
		}
	}

	// 检查数据行
	tests := []struct {
		row  int
		want []string
	}{
		{2, []string{"Alice", "30", "0", "12345.68", ""}},
		{3, []string{"Bob", "25", "0", "9876.54", "NotEmpty"}},
	}

	for _, tt := range tests {
		for ci, want := range tt.want {
			cell, _ := excelize.CoordinatesToCellName(ci+1, tt.row)
			val, _ := f.GetCellValue("Sheet2", cell)
			if val != want {
				t.Errorf("Row %d, Col %d: got %s, want %s", tt.row, ci+1, val, want)
			}
		}
	}
}

func TestStreamWriter(t *testing.T) {
	// 初始化文件
	file, err := NewFile()
	if err != nil {
		t.Fatalf("NewFile failed: %v", err)
	}

	// 创建StreamWriter
	writer := NewStreamWriter(file, "Sheet3", 5)
	if err := writer.Start(); err != nil {
		t.Fatalf("Start failed: %v", err)
	}

	// 写入数据
	err = writer.Write(TestData{
		Name:        "Charlie",
		Age:         35,
		Salary:      54321.987,
		EmptyStr:    "",
		Placeholder: "",
	})
	if err != nil {
		t.Fatalf("Write failed: %v", err)
	}

	err = writer.Write(TestData{
		Name:        "David",
		Age:         40,
		Salary:      87654.321,
		EmptyStr:    "SomeValue",
		Placeholder: "",
	})
	if err != nil {
		t.Fatalf("Write failed: %v", err)
	}

	// 关闭写入器
	if err := writer.Close(); err != nil {
		t.Fatalf("Close failed: %v", err)
	}

	// 保存文件到临时路径验证
	tmpFile := "test_stream_write.xlsx"
	if err := file.XL.SaveAs(tmpFile); err != nil {
		t.Fatalf("SaveAs failed: %v", err)
	}
	defer os.Remove(tmpFile)

	// 读取文件验证
	f, err := excelize.OpenFile(tmpFile)
	if err != nil {
		t.Fatalf("OpenFile failed: %v", err)
	}

	// 检查表头
	headers := []string{"Name", "Age", "Age2", "Salary", "EmptyStr"}
	for ci, h := range headers {
		cell, _ := excelize.CoordinatesToCellName(ci+1, 1)
		val, err := f.GetCellValue("Sheet3", cell)
		if err != nil {
			t.Fatalf("GetCellValue failed: %v", err)
		}
		if val != h {
			t.Errorf("Header mismatch: got %s, want %s", val, h)
		}
	}

	// 检查数据行
	tests := []struct {
		row  int
		want []string
	}{
		{2, []string{"Charlie", "35", "0", "54321.99", ""}},
		{3, []string{"David", "40", "0", "87654.32", "SomeValue"}},
	}

	for _, tt := range tests {
		for ci, want := range tt.want {
			cell, _ := excelize.CoordinatesToCellName(ci+1, tt.row)
			val, _ := f.GetCellValue("Sheet3", cell)
			if val != want {
				t.Errorf("Row %d, Col %d: got %s, want %s", tt.row, ci+1, val, want)
			}
		}
	}
}
