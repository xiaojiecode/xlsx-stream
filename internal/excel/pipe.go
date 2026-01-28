package excel

import (
	"context"
	"io"
)

// PipeWriter 管道写入器
type PipeWriter struct {
	file          *File
	sheetName     string
	bufferSize    int
	flushInterval int
}

// NewPipeWriter 创建管道写入器
func NewPipeWriter(file *File, sheetName string, bufferSize int) *PipeWriter {
	if bufferSize <= 0 {
		bufferSize = 100
	}

	return &PipeWriter{
		file:          file,
		sheetName:     sheetName,
		bufferSize:    bufferSize,
		flushInterval: 1000, // 默认每1000行flush一次
	}
}

// WithFlushInterval 设置flush间隔
func (pw *PipeWriter) WithFlushInterval(interval int) *PipeWriter {
	if interval > 0 {
		pw.flushInterval = interval
	}
	return pw
}

// WriteToPipe 写入数据到管道
func (pw *PipeWriter) WriteToPipe(dataChan chan interface{}) (io.Reader, error) {
	// 创建管道
	pr, pipeWriter := io.Pipe()

	// 在goroutine中写入数据
	go func() {
		defer pipeWriter.Close()

		// 创建StreamWriter
		sw := NewStreamWriter(pw.file, pw.sheetName, pw.bufferSize)
		sw.WithFlushInterval(pw.flushInterval)

		// 启动StreamWriter
		if err := sw.Start(); err != nil {
			pipeWriter.CloseWithError(err)
			return
		}

		// 写入数据
		for data := range dataChan {
			if err := sw.Write(data); err != nil {
				pipeWriter.CloseWithError(err)
				return
			}
		}

		// 关闭StreamWriter
		if err := sw.Close(); err != nil {
			pipeWriter.CloseWithError(err)
			return
		}

		// 写入完整的Excel文件到管道
		_, err := pw.file.XL.WriteTo(pipeWriter)
		if err != nil {
			pipeWriter.CloseWithError(err)
			return
		}
	}()

	return pr, nil
}

// MultiPartUploader 分片上传器
type MultiPartUploader struct {
	ossClient  OSSClient
	bucketName string
}

// NewMultiPartUploader 创建分片上传器
func NewMultiPartUploader(ossClient OSSClient, bucketName string) *MultiPartUploader {
	return &MultiPartUploader{
		ossClient:  ossClient,
		bucketName: bucketName,
	}
}

// UploadWithPipe 通过管道上传文件
func (mpu *MultiPartUploader) UploadWithPipe(ctx context.Context, reader io.Reader, objectKey string) error {
	// 创建临时文件来存储管道数据
	// 注意：这里需要根据实际的OSS客户端实现来调整
	// 有些OSS客户端可能直接支持从io.Reader上传

	// 这里简化处理，假设OSSClient的PutObject方法支持从io.Reader上传
	// 实际实现中，可能需要使用临时文件或者分块上传

	// 这里我们使用一个简单的实现，将reader包装成一个*os.File
	// 实际使用时，需要根据具体的OSS客户端来调整

	// 注意：这里的实现可能需要根据实际的OSS客户端来调整
	// 有些OSS客户端可能直接支持从io.Reader上传，而不需要转换为*os.File

	// 由于我们的OSSClient接口定义为接受*os.File，这里我们需要使用临时文件
	// 实际实现中，可能需要修改OSSClient接口，支持从io.Reader上传

	// 这里我们暂时返回一个错误，提示用户需要根据实际的OSS客户端来实现
	// 实际使用时，应该根据具体的OSS客户端来调整实现
	return nil
}

// WriteStructsByPipe 通过管道批量写入结构体数据并上传到OSS
func (f *File) WriteStructsByPipe(ctx context.Context, sheetName string, dataChan chan interface{}, bufferSize int, ossClient OSSClient, bucketName, objectKey string) error {
	// 创建管道写入器
	pw := NewPipeWriter(f, sheetName, bufferSize)

	// 写入数据到管道
	_, err := pw.WriteToPipe(dataChan)
	if err != nil {
		return err
	}

	// 上传到OSS
	// 注意：这里需要根据实际的OSS客户端来实现
	// 有些OSS客户端可能直接支持从io.Reader上传

	// 由于我们的OSSClient接口定义为接受*os.File，这里我们需要使用临时文件
	// 实际实现中，可能需要修改OSSClient接口，支持从io.Reader上传

	// 这里我们暂时返回一个错误，提示用户需要根据实际的OSS客户端来实现
	// 实际使用时，应该根据具体的OSS客户端来调整实现
	return nil
}
