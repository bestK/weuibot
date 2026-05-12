package utils

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/go-resty/resty/v2"
)

// IsURL 判断字符串是否为 HTTP/HTTPS URL
func IsURL(s string) bool {
	return strings.HasPrefix(s, "http://") || strings.HasPrefix(s, "https://")
}

// FileExists 检查文件是否存在
func FileExists(path string) bool {
	_, err := os.Stat(path)
	return err == nil
}

// DownloadFile 下载文件到临时目录
// url: 下载地址
// filename: 可选的文件名（用于推断扩展名）
// 返回下载后的临时文件路径
func DownloadFile(url string, filename string) (string, error) {
	client := resty.New()

	// 确定文件扩展名
	ext := ""
	if filename != "" {
		ext = filepath.Ext(filename)
	}
	if ext == "" {
		ext = filepath.Ext(url)
	}

	// 创建临时文件
	tmpFile, err := os.CreateTemp("", "weuibot_download_*"+ext)
	if err != nil {
		// 无法创建带扩展名的临时文件，尝试不带扩展名
		tmpFile, err = os.CreateTemp("", "weuibot_download_*")
		if err != nil {
			return "", fmt.Errorf("创建临时文件失败: %v", err)
		}
	}
	defer tmpFile.Close()
	tmpPath := tmpFile.Name()

	resp, err := client.R().
		SetOutput(tmpPath).
		Get(url)

	if err != nil {
		os.Remove(tmpPath)
		return "", fmt.Errorf("下载请求失败: %v", err)
	}

	if resp.IsError() {
		os.Remove(tmpPath)
		return "", fmt.Errorf("下载失败，状态码: %d", resp.StatusCode())
	}

	return tmpPath, nil
}

// BuildAtPrefix 构建 @ 前缀字符串
func BuildAtPrefix(atList []string) string {
	if len(atList) == 0 {
		return ""
	}
	var builder strings.Builder
	for _, at := range atList {
		builder.WriteString("@")
		builder.WriteString(at)
		builder.WriteString(" ")
	}
	return builder.String()
}
