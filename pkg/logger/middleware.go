package logger

import (
	"time"

	"github.com/gofiber/fiber/v2"
)

// FiberMiddleware 创建 Fiber 请求/响应日志中间件
// 根据配置的 logRequest 参数决定是否启用
func FiberMiddleware(logRequest bool) fiber.Handler {
	if !logRequest {
		// 未启用请求日志，直接跳过
		return func(c *fiber.Ctx) error {
			return c.Next()
		}
	}

	return func(c *fiber.Ctx) error {
		start := time.Now()

		// 处理请求
		err := c.Next()

		// 计算耗时
		latency := time.Since(start)
		status := c.Response().StatusCode()

		// 根据状态码选择日志级别
		event := Info()
		if status >= 500 {
			event = Error()
		} else if status >= 400 {
			event = Warn()
		}

		// 记录请求日志
		event.
			Str("method", c.Method()).
			Str("path", c.Path()).
			Int("status", status).
			Dur("latency", latency).
			Str("ip", c.IP()).
			Str("user_agent", c.Get("User-Agent")).
			Msg("HTTP 请求")

		return err
	}
}
