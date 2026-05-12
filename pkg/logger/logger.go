package logger

import (
	"io"
	"os"
	"path/filepath"
	"sync"
	"time"

	"github.com/bestk/weuibot/backend/config"
	"github.com/rs/zerolog"
	"gopkg.in/natefinch/lumberjack.v2"
)

var (
	appLogger    zerolog.Logger
	once         sync.Once
	extraWriters []io.Writer // 额外的 Writer（如 GUI 文本框）
	fanout       = &fanoutWriter{}
	mu           sync.RWMutex
)

type fanoutWriter struct {
	mu      sync.RWMutex
	writers []io.Writer
}

func (w *fanoutWriter) Write(p []byte) (n int, err error) {
	w.mu.RLock()
	writers := append([]io.Writer(nil), w.writers...)
	w.mu.RUnlock()

	for _, writer := range writers {
		if writer == nil {
			continue
		}
		_, _ = writer.Write(p)
	}

	return len(p), nil
}

func (w *fanoutWriter) setWriters(writers []io.Writer) {
	w.mu.Lock()
	defer w.mu.Unlock()
	w.writers = writers
}

func (w *fanoutWriter) addWriter(writer io.Writer) {
	if writer == nil {
		return
	}
	w.mu.Lock()
	defer w.mu.Unlock()
	w.writers = append(w.writers, writer)
}

// Init 初始化全局日志器，应在应用启动时调用一次
func Init(cfg config.LogConfig) {
	once.Do(func() {
		initLogger(cfg)
	})
}

// initLogger 内部初始化逻辑
func initLogger(cfg config.LogConfig) {
	var writers []io.Writer

	// 控制台输出
	if cfg.Console {
		consoleWriter := zerolog.ConsoleWriter{
			Out:        os.Stdout,
			TimeFormat: time.DateTime,
			NoColor:    false,
		}
		writers = append(writers, consoleWriter)
	}

	// 文件输出（带轮转）
	if cfg.FilePath != "" {
		// 确保日志目录存在
		logDir := filepath.Dir(cfg.FilePath)
		if err := os.MkdirAll(logDir, 0755); err != nil {
			// 目录创建失败时回退到仅控制台
			writers = append(writers, os.Stderr)
		} else {
			fileWriter := &lumberjack.Logger{
				Filename:   cfg.FilePath,
				MaxSize:    cfg.Rotation.MaxSize,
				MaxBackups: cfg.Rotation.MaxBackups,
				MaxAge:     cfg.Rotation.MaxAge,
				Compress:   cfg.Rotation.Compress,
				LocalTime:  true,
			}
			writers = append(writers, fileWriter)
		}
	}

	// 添加额外的 Writer（如 GUI）
	mu.RLock()
	for _, w := range extraWriters {
		writers = append(writers, w)
	}
	mu.RUnlock()

	// 如果没有任何 Writer，默认输出到 stdout
	if len(writers) == 0 {
		writers = append(writers, os.Stdout)
	}

	fanout.setWriters(writers)

	// 设置日志级别
	level, err := zerolog.ParseLevel(cfg.Level)
	if err != nil {
		level = zerolog.InfoLevel
	}
	zerolog.SetGlobalLevel(level)

	// 设置时间格式
	zerolog.TimeFieldFormat = time.DateTime

	// 创建 logger
	appLogger = zerolog.New(fanout).
		With().
		Timestamp().
		Logger()
}

// Get 获取全局日志器
func Get() zerolog.Logger {
	return appLogger
}

// AddWriter 添加额外的 Writer（如 GUI 文本框），必须在 Init 之前调用
func AddWriter(w io.Writer) {
	mu.Lock()
	defer mu.Unlock()
	extraWriters = append(extraWriters, w)
	fanout.addWriter(w)
}

// LogHookFunc 日志 hook 回调类型
type LogHookFunc func(level, msg string)

// hookWriter 将 zerolog JSON 输出解析后回调
type hookWriter struct {
	fn LogHookFunc
}

func (w *hookWriter) Write(p []byte) (n int, err error) {
	// zerolog 输出 JSON: {"level":"info","time":"...","message":"..."}
	var level, msg string
	raw := string(p)
	if i := indexOf(raw, `"level":"`); i >= 0 {
		s := raw[i+9:]
		if j := indexOf(s, `"`); j >= 0 {
			level = s[:j]
		}
	}
	if i := indexOf(raw, `"message":"`); i >= 0 {
		s := raw[i+11:]
		if j := indexOf(s, `"`); j >= 0 {
			msg = s[:j]
		}
	}
	if msg == "" {
		// fallback: try "msg" field
		if i := indexOf(raw, `"msg":"`); i >= 0 {
			s := raw[i+7:]
			if j := indexOf(s, `"`); j >= 0 {
				msg = s[:j]
			}
		}
	}
	if msg != "" {
		w.fn(level, msg)
	}
	return len(p), nil
}

func indexOf(s, substr string) int {
	for i := 0; i+len(substr) <= len(s); i++ {
		if s[i:i+len(substr)] == substr {
			return i
		}
	}
	return -1
}

// AddHook 注册日志 hook，每条日志触发回调
func AddHook(fn LogHookFunc) {
	fanout.addWriter(&hookWriter{fn: fn})
}

// Writer 返回日志器的 io.Writer 接口，可用于桥接标准 log 包
func Writer() io.Writer {
	return &appLogger
}

// Info 返回 Info 级别事件，支持链式调用
func Info() *zerolog.Event {
	return appLogger.Info()
}

// Debug 返回 Debug 级别事件，支持链式调用
func Debug() *zerolog.Event {
	return appLogger.Debug()
}

// Warn 返回 Warn 级别事件，支持链式调用
func Warn() *zerolog.Event {
	return appLogger.Warn()
}

// Error 返回 Error 级别事件，支持链式调用
func Error() *zerolog.Event {
	return appLogger.Error()
}

// Fatal 返回 Fatal 级别事件，支持链式调用
func Fatal() *zerolog.Event {
	return appLogger.Fatal()
}

// --- Printf 风格便捷方法（各级别） ---

// Infof 以 Info 级别输出格式化日志
func Infof(format string, v ...interface{}) {
	appLogger.Info().Msgf(format, v...)
}

// Debugf 以 Debug 级别输出格式化日志
func Debugf(format string, v ...interface{}) {
	appLogger.Debug().Msgf(format, v...)
}

// Warnf 以 Warn 级别输出格式化日志
func Warnf(format string, v ...interface{}) {
	appLogger.Warn().Msgf(format, v...)
}

// Errorf 以 Error 级别输出格式化日志
func Errorf(format string, v ...interface{}) {
	appLogger.Error().Msgf(format, v...)
}

// Fatalf 以 Fatal 级别输出格式化日志（输出后进程退出）
func Fatalf(format string, v ...interface{}) {
	appLogger.Fatal().Msgf(format, v...)
}

// --- 兼容标准 log 包的便捷方法 ---

// Printf 以 Info 级别输出，兼容 log.Printf
func Printf(format string, v ...interface{}) {
	appLogger.Info().Msgf(format, v...)
}

// Println 以 Info 级别输出，兼容 log.Println
func Println(v ...interface{}) {
	appLogger.Info().Msgf("%v", v...)
}
