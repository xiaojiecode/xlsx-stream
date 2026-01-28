package main

import (
	"fmt"
	"log"
	"time"

	"github.com/xuri/excelize/v2"
	"xlsx-stream/internal/excel"
)

// 示例1：员工数据结构体
type Employee1 struct {
	ID         int       `excel:"ID,format=0"`
	Name       string    `excel:"姓名"`
	Age        int       `excel:"年龄,format=0"`
	Salary     float64   `excel:"薪资,format=0.00"`
	HireDate   time.Time `excel:"入职日期,format=yyyy-mm-dd"`
	Department string    `excel:"部门"`
	Address    string    `excel:"地址,omitempty"`
	Ignore     string    `excel:"_"`
}

// 示例2：销售数据结构体
type SalesData struct {
	ProductID   string  `excel:"产品ID"`
	ProductName string  `excel:"产品名称"`
	Quantity    int     `excel:"数量,format=0"`
	UnitPrice   float64 `excel:"单价,format=0.00"`
	TotalAmount float64 `excel:"总金额,format=0.00"`
	SaleDate    string  `excel:"销售日期"`
}

func main1() {
	fmt.Println("Excel Stream 高级示例")
	fmt.Println("=====================")

	// 示例1：多Sheet操作与批量数据导出
	example1_MultiSheet()

	// 示例2：基于channel的大规模流式导出
	example2_LargeStreamExport()

	// 示例3：自定义样式与格式
	example3_CustomStyles()

	fmt.Println("\n示例执行完成！")
}

// 示例1：多Sheet操作与批量数据导出
func example1_MultiSheet() {
	fmt.Println("\n示例1：多Sheet操作与批量数据导出")

	// 创建Excel文件
	file, err := excel.NewFile()
	if err != nil {
		log.Fatalf("创建文件失败: %v", err)
	}

	// 准备员工数据
	employeeData := []Employee1{
		{ID: 1, Name: "张三", Age: 28, Salary: 15000.50, HireDate: time.Now().AddDate(-2, 0, 0), Department: "技术部", Address: "北京市朝阳区"},
		{ID: 2, Name: "李四", Age: 32, Salary: 20000.75, HireDate: time.Now().AddDate(-3, 0, 0), Department: "产品部", Address: "上海市浦东新区"},
		{ID: 3, Name: "王五", Age: 25, Salary: 12000.00, HireDate: time.Now().AddDate(-1, 0, 0), Department: "市场部", Address: ""},
		{ID: 4, Name: "赵六", Age: 30, Salary: 18000.00, HireDate: time.Now().AddDate(-2, 6, 0), Department: "技术部", Address: "广州市天河区"},
		{ID: 5, Name: "钱七", Age: 35, Salary: 25000.50, HireDate: time.Now().AddDate(-4, 0, 0), Department: "管理层", Address: "深圳市南山区"},
	}

	// 写入员工数据到Sheet1
	if err := file.WriteStructs("员工信息", employeeData); err != nil {
		log.Fatalf("写入员工数据失败: %v", err)
	}

	// 准备销售数据
	salesData := []SalesData{
		{ProductID: "P001", ProductName: "笔记本电脑", Quantity: 10, UnitPrice: 5999.99, TotalAmount: 59999.90, SaleDate: "2026-01-01"},
		{ProductID: "P002", ProductName: "智能手机", Quantity: 20, UnitPrice: 3999.99, TotalAmount: 79999.80, SaleDate: "2026-01-02"},
		{ProductID: "P003", ProductName: "平板电脑", Quantity: 15, UnitPrice: 2999.99, TotalAmount: 44999.85, SaleDate: "2026-01-03"},
		{ProductID: "P004", ProductName: "智能手表", Quantity: 30, UnitPrice: 1299.99, TotalAmount: 38999.70, SaleDate: "2026-01-04"},
		{ProductID: "P005", ProductName: "无线耳机", Quantity: 50, UnitPrice: 799.99, TotalAmount: 39999.50, SaleDate: "2026-01-05"},
	}

	// 写入销售数据到Sheet2
	if err := file.WriteStructs("销售数据", salesData); err != nil {
		log.Fatalf("写入销售数据失败: %v", err)
	}

	// 保存文件
	if err := file.XL.SaveAs("example1_multi_sheet.xlsx"); err != nil {
		log.Fatalf("保存文件失败: %v", err)
	}

	fmt.Println("✓ 多Sheet操作完成，文件已保存为: example1_multi_sheet.xlsx")
}

// 示例2：基于channel的大规模流式导出
func example2_LargeStreamExport() {
	fmt.Println("\n示例2：基于channel的大规模流式导出")

	// 创建Excel文件
	file, err := excel.NewFile()
	if err != nil {
		log.Fatalf("创建文件失败: %v", err)
	}

	// 创建数据channel，设置较大的缓冲区
	dataChan := make(chan interface{}, 1000)

	// 启动goroutine发送大规模数据
	go func() {
		fmt.Println("开始生成大规模测试数据...")

		// 生成10000条员工数据
		for i := 1; i <= 10000; i++ {
			employee := Employee1{
				ID:         i,
				Name:       fmt.Sprintf("员工%d", i),
				Age:        20 + (i % 30),
				Salary:     10000.00 + float64(i*100),
				HireDate:   time.Now().AddDate(-(i % 5), 0, 0),
				Department: []string{"技术部", "产品部", "市场部", "销售部", "财务部"}[i%5],
				Address:    fmt.Sprintf("地址%d", i),
			}

			// 每1000条数据打印一次进度
			if i%1000 == 0 {
				fmt.Printf("已生成 %d 条数据\n", i)
			}

			// 发送数据到channel
			dataChan <- employee
		}

		// 关闭channel
		close(dataChan)
		fmt.Println("数据发送完成，共生成10000条数据")
	}()

	// 使用流式写入，设置较大的缓冲区
	fmt.Println("开始流式写入Excel文件...")
	if err := file.WriteStructsByChan("大规模员工数据", dataChan, 1000); err != nil {
		log.Fatalf("流式写入失败: %v", err)
	}

	// 保存文件
	if err := file.XL.SaveAs("example2_large_stream.xlsx"); err != nil {
		log.Fatalf("保存文件失败: %v", err)
	}

	fmt.Println("✓ 大规模流式导出完成，文件已保存为: example2_large_stream.xlsx")
	fmt.Println("  该文件包含10000条员工数据，展示了流式导出的性能优势")
}

// 示例3：自定义样式与格式
func example3_CustomStyles() {
	fmt.Println("\n示例3：自定义样式与格式")

	// 创建Excel文件
	file, err := excel.NewFile()
	if err != nil {
		log.Fatalf("创建文件失败: %v", err)
	}

	// 创建自定义样式
	titleStyle, err := excel.NewStyle(file.XL, &excelize.Style{
		Font: &excelize.Font{
			Bold:  true,
			Size:  16,
			Color: "#000000",
		},
		Alignment: &excelize.Alignment{
			Horizontal: "center",
			Vertical:   "center",
		},
		Fill: excelize.Fill{
			Type:    "pattern",
			Color:   []string{"#E0EBF5"},
			Pattern: 1,
		},
	})
	if err != nil {
		log.Fatalf("创建标题样式失败: %v", err)
	}

	// 设置活动Sheet
	if err := file.SetActiveSheet("样式示例"); err != nil {
		log.Fatalf("设置Sheet失败: %v", err)
	}

	// 写入标题
	file.XL.SetCellValue("样式示例", "A1", "Excel样式与格式示例")
	file.XL.MergeCell("样式示例", "A1", "F1")
	file.XL.SetCellStyle("样式示例", "A1", "F1", titleStyle.ID)

	// 准备测试数据
	testData := []SalesData{
		{ProductID: "P001", ProductName: "超级笔记本", Quantity: 50, UnitPrice: 8999.99, TotalAmount: 449999.50, SaleDate: "2026-01-01"},
		{ProductID: "P002", ProductName: "智能手机Pro", Quantity: 100, UnitPrice: 5999.99, TotalAmount: 599999.00, SaleDate: "2026-01-02"},
		{ProductID: "P003", ProductName: "平板电脑", Quantity: 80, UnitPrice: 3999.99, TotalAmount: 319999.20, SaleDate: "2026-01-03"},
		{ProductID: "P004", ProductName: "智能手表", Quantity: 200, UnitPrice: 1999.99, TotalAmount: 399998.00, SaleDate: "2026-01-04"},
		{ProductID: "P005", ProductName: "无线耳机", Quantity: 300, UnitPrice: 999.99, TotalAmount: 299997.00, SaleDate: "2026-01-05"},
	}

	// 使用传统方式写入数据
	if err := file.WriteStructs("样式示例", testData); err != nil {
		log.Fatalf("写入数据失败: %v", err)
	}

	// 调整列宽
	file.XL.SetColWidth("样式示例", "A", "F", 15)

	// 保存文件
	if err := file.XL.SaveAs("example3_custom_styles.xlsx"); err != nil {
		log.Fatalf("保存文件失败: %v", err)
	}

	fmt.Println("✓ 自定义样式与格式示例完成，文件已保存为: example3_custom_styles.xlsx")
	fmt.Println("  该文件展示了标题合并、自定义样式和列宽调整等功能")
}
