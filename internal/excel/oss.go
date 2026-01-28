package excel

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"time"
)

// OSSClient OSS客户端接口
type OSSClient interface {
	PutObject(ctx context.Context, bucketName, objectKey string, file *os.File) error
}

// Uploader 文件上传器
type Uploader struct {
	ossClient  OSSClient
	bucketName string
	tempDir    string
}

// NewUploader 创建文件上传器
func NewUploader(ossClient OSSClient, bucketName string) *Uploader {
	tempDir := "/tmp"
	return &Uploader{
		ossClient:  ossClient,
		bucketName: bucketName,
		tempDir:    tempDir,
	}
}

// WithTempDir 设置临时目录
func (u *Uploader) WithTempDir(tempDir string) *Uploader {
	u.tempDir = tempDir
	return u
}

// CreateTempFile 创建临时文件
func (u *Uploader) CreateTempFile(prefix string) (string, error) {
	// 生成唯一的临时文件名
	timestamp := time.Now().Format("20060102_150405")
	filename := fmt.Sprintf("%s_%s.xlsx", prefix, timestamp)
	tempFile := filepath.Join(u.tempDir, filename)

	// 创建临时文件目录
	if err := os.MkdirAll(u.tempDir, 0755); err != nil {
		return "", err
	}

	return tempFile, nil
}

// UploadFile 上传文件到OSS
func (u *Uploader) UploadFile(ctx context.Context, tempFile, objectKey string) error {
	// 打开临时文件
	file, err := os.Open(tempFile)
	if err != nil {
		return err
	}
	defer file.Close()

	// 上传到OSS
	if err := u.ossClient.PutObject(ctx, u.bucketName, objectKey, file); err != nil {
		return err
	}

	return nil
}

// CleanupTempFile 清理临时文件
func (u *Uploader) CleanupTempFile(tempFile string) error {
	if tempFile == "" {
		return nil
	}

	// 检查文件是否存在
	if _, err := os.Stat(tempFile); os.IsNotExist(err) {
		return nil
	}

	// 删除临时文件
	return os.Remove(tempFile)
}

// UploadExcel 上传Excel文件到OSS（推荐方案）
func (u *Uploader) UploadExcel(ctx context.Context, tempFile, objectKey string) error {
	// 上传文件
	if err := u.UploadFile(ctx, tempFile, objectKey); err != nil {
		return err
	}

	// 清理临时文件
	if err := u.CleanupTempFile(tempFile); err != nil {
		return err
	}

	return nil
}
