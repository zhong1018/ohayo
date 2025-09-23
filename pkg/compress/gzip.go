package compress

import (
	"bytes"
	"compress/gzip"
	"encoding/base64"
	"io"
)

// GzipCompress 压缩字符串
func GzipCompress(data string) (string, error) {
	var buf bytes.Buffer
	// 创建 gzip.Writer，将数据压缩写入 buffer
	gzipWriter := gzip.NewWriter(&buf)

	// 将字符串数据写入 gzip.Writer
	_, err := gzipWriter.Write([]byte(data))
	if err != nil {
		return "", err
	}

	// 关闭 gzip.Writer 完成压缩过程
	if err := gzipWriter.Close(); err != nil {
		return "", err
	}

	// 返回压缩后的字节数组
	return base64.StdEncoding.EncodeToString(buf.Bytes()), nil
}

// GzipDecompress 解压缩 gzip 数据
func GzipDecompress(compressedData string) (string, error) {
	compressedDataBytes, err := base64.StdEncoding.DecodeString(compressedData)
	if err != nil {
		return "", err
	}

	// 创建一个 bytes.Reader，传递给 gzip.Reader 进行解压
	reader, err := gzip.NewReader(bytes.NewReader(compressedDataBytes))
	if err != nil {
		return "", err
	}
	defer reader.Close()

	// 读取解压缩后的数据
	var result bytes.Buffer
	_, err = io.Copy(&result, reader)
	if err != nil {
		return "", err
	}

	// 返回解压后的字符串
	return result.String(), nil
}
