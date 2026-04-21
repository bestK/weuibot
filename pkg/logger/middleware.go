package logger

import (
	"strings"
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
		bodyStr := ""
		bodyLen := 0
		bodyTruncated := false
		if m := c.Method(); m == fiber.MethodPost || m == fiber.MethodPut || m == fiber.MethodPatch {
			body := c.Body()
			bodyLen = len(body)
			if bodyLen > 0 {
				limit := 4096
				if bodyLen > limit {
					body = body[:limit]
					bodyTruncated = true
				}
				if !strings.Contains(c.Get(fiber.HeaderContentType), "multipart/") {
					if !strings.Contains(string(body), "\x00") {
						bodyStr = string(body)
					}
				}
			}
		}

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
		logEvent := event.
			Str("method", c.Method()).
			Str("path", c.Path()).
			Int("status", status).
			Dur("latency", latency).
			Str("ip", c.IP()).
			Str("user_agent", c.Get("User-Agent"))
		if bodyLen > 0 {
			logEvent = logEvent.Int("body_len", bodyLen).Bool("body_truncated", bodyTruncated)
			if bodyStr != "" {
				logEvent = logEvent.Str("body", bodyStr)
			}
		}
		logEvent.Msg("HTTP 请求")

		return err
	}
}
