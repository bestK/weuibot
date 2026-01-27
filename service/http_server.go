package service

import (
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strings"

	"github.com/go-resty/resty/v2"
	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/logger"
)

type HttpServer struct {
	app        *fiber.App
	ahkService *AhkService
	port       int
}

type MsgRequest struct {
	AtList  []string `json:"atList"`
	Content string   `json:"content"`
	Name    string   `json:"name"`
	MsgType string   `json:"msgType"`
}

func NewHttpServer(ahkService *AhkService, port int) *HttpServer {
	app := fiber.New(fiber.Config{
		DisableStartupMessage: true,
	})

	app.Use(logger.New())

	s := &HttpServer{
		app:        app,
		ahkService: ahkService,
		port:       port,
	}

	s.setupRoutes()
	return s
}

func (s *HttpServer) setupRoutes() {
	api := s.app.Group("/api/v1")
	api.Post("/msg", s.handleSendMessage)
}

func (s *HttpServer) Start() error {
	addr := fmt.Sprintf(":%d", s.port)
	log.Printf("HTTP Server Start Success %s", addr)
	return s.app.Listen(addr)
}

func (s *HttpServer) handleSendMessage(c *fiber.Ctx) error {
	var req MsgRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "无效的请求格式",
		})
	}

	if req.Name == "" || req.Content == "" {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "name 和 content 不能为空",
		})
	}

	switch req.MsgType {
	case "text":
		return s.processSendText(c, &req)
	case "file":
		return s.processSendFile(c, &req)
	default:
		// 默认为 text
		if req.MsgType == "" {
			return s.processSendText(c, &req)
		}
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
			"error": "不支持的 msgType",
		})
	}
}

func (s *HttpServer) processSendText(c *fiber.Ctx, req *MsgRequest) error {
	content := req.Content

	// 处理 AtList
	if len(req.AtList) > 0 {
		atPrefix := ""
		for _, at := range req.AtList {
			atPrefix += "@" + at + " "
		}
		content = atPrefix + content
	}

	ret, err := s.ahkService.CallFuncSync("SendText", []interface{}{req.Name, content})
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": fmt.Sprintf("AHK 调用失败: %v", err),
		})
	}

	return c.JSON(fiber.Map{
		"code": 200,
		"data": ret,
		"msg":  "success",
	})
}

func (s *HttpServer) processSendFile(c *fiber.Ctx, req *MsgRequest) error {
	filePath := req.Content

	// 检查是否为 URL
	if strings.HasPrefix(filePath, "http://") || strings.HasPrefix(filePath, "https://") {
		// 下载文件
		downloadPath, err := s.downloadFile(filePath)
		if err != nil {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
				"error": fmt.Sprintf("下载文件失败: %v", err),
			})
		}
		defer os.Remove(downloadPath)
		filePath = downloadPath
	} else {
		// 本地文件验证
		if _, err := os.Stat(filePath); os.IsNotExist(err) {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
				"error": fmt.Sprintf("本地文件不存在: %s", filePath),
			})
		}
	}

	// 再次验证文件是否存在
	if _, err := os.Stat(filePath); os.IsNotExist(err) {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": "文件处理失败，目标文件不存在",
		})
	}

	// 转换为绝对路径
	absPath, err := filepath.Abs(filePath)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": fmt.Sprintf("获取绝对路径失败: %v", err),
		})
	}

	log.Printf("SendFile: %s", absPath)

	ret, err := s.ahkService.CallFuncSync("SendFile", []interface{}{req.Name, absPath})
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
			"error": fmt.Sprintf("AHK 调用失败: %v", err),
		})
	}

	return c.JSON(fiber.Map{
		"code": 200,
		"data": ret,
		"msg":  "success",
	})
}

func (s *HttpServer) downloadFile(url string) (string, error) {
	client := resty.New()

	// 创建临时文件
	tmpFile, err := os.CreateTemp("", "weuibot_download_*"+filepath.Ext(url))
	if err != nil {
		// 如果无法从 url 获取扩展名，尝试默认
		tmpFile, err = os.CreateTemp("", "weuibot_download_*")
		if err != nil {
			return "", err
		}
	}
	defer tmpFile.Close()
	tmpPath := tmpFile.Name()

	resp, err := client.R().
		SetOutput(tmpPath).
		Get(url)

	if err != nil {
		return "", err
	}

	if resp.IsError() {
		return "", fmt.Errorf("下载失败，状态码: %d", resp.StatusCode())
	}

	// 如果 URL 没有扩展名，尝试从 Content-Type 推断（简略处理，或者直接依赖 AHK 对文件的处理能力）
	// 这里目前假设 URL 或者 Content-Disposition 能够让文件被正确识别，或者 AHK 发送时不关心后缀
	// SendFile 逻辑中 AHK 脚本主要是复制到剪贴板，这可能需要正确的文件后缀

	return tmpPath, nil
}
