package utils

import (
	"crypto/md5"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"os"
	"path/filepath"

	"runtime/debug"
	"strings"
	"time"
)

var (
	cwd       string
	devMode   string = "true"  // 开发模式标志（默认 true，通过 main 包初始化）
	debugMode string = "false" // 调试模式标志（默认 false，通过 main 包初始化）
)

// SetDevMode 设置开发模式（由 main 包调用，传入编译时注入的值）
func SetDevMode(mode string) {
	devMode = mode
}

func SetDebugMode(mode string) {
	debugMode = mode
}

// IsDevMode 判断是否为开发模式
// 通过编译时注入的 DevMode 变量来判断，避免路径误判
func IsDevMode() bool {
	return devMode == "true"
}

func IsDebugMode() bool {
	return debugMode == "true"
}

func isDebugExe(exePath string) bool {
	name := strings.ToLower(filepath.Base(exePath))

	return strings.Contains(name, "_debug") ||
		strings.Contains(name, "dlv") ||
		strings.HasSuffix(name, ".test")
}

func GetProjectRoot() (string, error) {
	if cwd != "" {
		return cwd, nil
	}

	if exePath, err := os.Executable(); err == nil {
		exeDir := filepath.Dir(exePath)

		// 1️⃣ 真·生产 exe（排除 debug、go-build、temp、wails dev 的 build/bin）
		if !isDebugExe(exePath) &&
			!strings.Contains(exeDir, "go-build") &&
			!strings.Contains(exeDir, os.TempDir()) &&
			!strings.HasSuffix(filepath.ToSlash(exeDir), "build/bin") {

			cwd = exeDir
			return cwd, nil
		}
	}

	// 2️⃣ Debug / dlv / go test → 向上找 go.mod
	dir, err := os.Getwd()
	if err != nil {
		return "", err
	}

	for {
		if _, err := os.Stat(filepath.Join(dir, "go.mod")); err == nil {
			cwd = dir
			return cwd, nil
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			break
		}
		dir = parent
	}

	return "", fmt.Errorf("无法定位项目根目录")
}

// urlencode
func UrlEncode(str string) string {
	return url.QueryEscape(str)
}

// GetStackTrace 获取当前的堆栈跟踪信息
func GetStackTrace() string {
	return string(debug.Stack())
}

func PathExists(path string) (bool, error) {
	_, err := os.Stat(path)
	if err == nil {
		return true, nil
	}
	if os.IsNotExist(err) {
		return false, nil
	}
	return false, err
}

func GetBase64String(path string) (string, error) {
	// 读取文件内容
	fileContent, err := os.ReadFile(path)
	if err != nil {
		return "", err
	}

	// 对文件内容进行 Base64 编码
	encodedContent := base64.StdEncoding.EncodeToString(fileContent)

	return encodedContent, nil
}

func GetMd5Hash(path string) (string, error) {
	// 读取文件内容
	fileContent, err := os.ReadFile(path)
	if err != nil {
		return "", err
	}

	// 计算 MD5 哈希值
	hash := md5.Sum(fileContent)
	hashString := hex.EncodeToString(hash[:])

	return hashString, nil
}

// GetLocalIP 获取内网IP地址
func GetLocalIP() string {
	addrs, err := net.InterfaceAddrs()
	if err != nil {
		return "unknown"
	}
	for _, addr := range addrs {
		if ipnet, ok := addr.(*net.IPNet); ok && !ipnet.IP.IsLoopback() {
			if ipnet.IP.To4() != nil {
				return ipnet.IP.String()
			}
		}
	}
	return "unknown"
}

// GetPublicIP 获取公网IP地址
func GetPublicIP() string {
	client := &http.Client{Timeout: 5 * time.Second}

	// 尝试多个公网IP查询服务
	services := []string{
		"https://api.ipify.org",
		"https://ifconfig.me/ip",
		"https://icanhazip.com",
	}

	for _, url := range services {
		resp, err := client.Get(url)
		if err != nil {
			continue
		}
		defer resp.Body.Close()

		body, err := io.ReadAll(resp.Body)
		if err != nil {
			continue
		}

		ip := strings.TrimSpace(string(body))
		if ip != "" {
			return ip
		}
	}
	return "unknown"
}

// toJsonString 将结构体转换为 JSON 字符串
func ToJsonString(obj interface{}) string {
	jsonStr, err := json.Marshal(obj)
	if err != nil {
		return ""
	}
	return string(jsonStr)
}

// ToTimeFloat64 解析成交时间（格式如 111713 表示 11:17:13）
// 返回今天对应时间的 time.Time
func ToTimeFloat64(timeVal float64) time.Time {
	// 将 float64 转为整数，如 111713
	t := int(timeVal)

	// 解析时分秒
	hour := t / 10000
	minute := (t % 10000) / 100
	second := t % 100

	// 使用今天的日期 + 解析出的时分秒
	now := time.Now()
	return time.Date(now.Year(), now.Month(), now.Day(), hour, minute, second, 0, now.Location())
}

func FormatTimeInt64(timeVal int64) string {
	return FormatTimeLayout(time.UnixMilli(timeVal), "2006-01-02 15:04:05")
}
func TimeToStr(timeVal time.Time) string {
	// 格式化为字符串 "2006-01-02 15:04:05"
	return timeVal.Format("2006-01-02 15:04:05")
}

func JoinAny[T any](arr []T, sep string) string {
	if len(arr) == 0 {
		return ""
	}

	var b strings.Builder
	for i, v := range arr {
		if i > 0 {
			b.WriteString(sep)
		}

		// 优先使用 Stringer
		if s, ok := any(v).(fmt.Stringer); ok {
			b.WriteString(s.String())
		} else {
			b.WriteString(fmt.Sprint(v))
		}
	}
	return b.String()
}

func ReadWindowsHosts() string {
	hosts, err := os.ReadFile("C:\\Windows\\System32\\drivers\\etc\\hosts")
	if err != nil {
		return ""
	}

	return string(hosts)
}

// GetDistinctCount 用于统计切片中某个“提取结果”的不重复数量
// T：泛型类型
// arr：任意类型的切片
// fn：字段提取函数，用来从 T 中取出一个 string 作为去重依据
func GetDistinctCount[T any, K comparable](arr []T, fn func(T) K) int {
	m := make(map[K]struct{})
	for _, v := range arr {
		m[fn(v)] = struct{}{}
	}
	return len(m)
}

func FormatTime(timeVal time.Time) string {
	return timeVal.Format("2006-01-02 15:04:05")
}

type TimeLayout string

const (
	TimeLayoutDefault TimeLayout = "2006-01-02 15:04:05"
	TimeLayoutDate    TimeLayout = "2006-01-02"
	TimeLayoutTime    TimeLayout = "15:04:05"
	TimeLayoutTimeMin TimeLayout = "15:04"
)

func FormatTimeLayout(timeVal time.Time, layout TimeLayout) string {
	return timeVal.Format(string(layout))
}

// If 模拟三元运算符
func If[T any](condition bool, trueVal, falseVal T) T {
	if condition {
		return trueVal
	}
	return falseVal
}
