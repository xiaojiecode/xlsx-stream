# xlsx-stream

[![Go Reference](https://pkg.go.dev/badge/github.com/yourname/xlsx-stream.svg)](https://pkg.go.dev/github.com/yourname/xlsx-stream)

`xlsx-stream` 是一个 Go 语言库，基于 [excelize](https://github.com/xuri/excelize) 封装，提供 **结构体流式序列化 Excel**、**自适应列宽**、**多 Sheet 支持**，并可以直接上传到 OSS。  
适合处理大规模数据导出，同时保持低内存消耗。

---

## 特性

- 支持 Go 结构体直接写入 Excel
- 流式写入，支持百万行以上数据导出
- 自适应列宽和表头样式
- 多 Sheet 支持
- 结构体 tag 支持 `excel:"Header"`，可忽略字段 `-`
- 支持将生成的 Excel 文件上传到 OSS
- 可扩展：自定义样式、字段格式化

---

## 安装

```bash
go get github.com/yourname/xlsx-stream
```

## 快速开始
流式导出结构体到 Excel
```go
package main

import (
    "log"
    "github.com/yourname/xlsx-stream/pkg/xlsxstream"
)

type User struct {
    ID    int64  `excel:"ID"`
    Name  string `excel:"Name"`
    Email string `excel:"Email"`
}

func main() {
    users := []User{
        {1, "Alice", "alice@example.com"},
        {2, "Bob", "bob@example.com"},
    }

    err := xlsxstream.ExportToExcel("Users", users, "users.xlsx")
    if err != nil {
        log.Fatal(err)
    }

    log.Println("Export success!")
}

```
直接上传 Excel 到 OSS
```go
url, err := xlsxstream.ExportAndUpload(users, "Users", "bucket/path/users.xlsx")
if err != nil {
    log.Fatal(err)
}
log.Println("File uploaded to:", url)

```

## 目录结构

```bash
xlsx-stream/
├── cmd/                     # demo
├── internal/                # 核心实现（excel/oss/schema）
├── pkg/xlsxstream/          # 对外 API
├── examples/                # 示例代码
├── scripts/                 # 构建/发布脚本
├── README.md
├── LICENSE
├── go.mod
└── go.sum

```