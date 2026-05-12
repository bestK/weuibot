package handler

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/bestk/weuibot/backend/service"
	"github.com/bestk/weuibot/backend/utils"
	"github.com/bestk/weuibot/pkg/logger"
	"github.com/bestk/weuibot/pkg/narrator"
	"github.com/gofiber/fiber/v2"
)

// MsgHandler 消息发送 handler
type MsgHandler struct {
	scriptService *service.ScriptService
}

func NewMsgHandler(scriptService *service.ScriptService) *MsgHandler {
	return &MsgHandler{scriptService: scriptService}
}

// SendMessageRequest 发送消息请求
type SendMessageRequest struct {
	Name     string   `json:"name"`
	Content  string   `json:"content"`
	MsgType  string   `json:"msgType,omitempty"`
	AtList   []string `json:"atList,omitempty"`
	Filename string   `json:"filename,omitempty"`
}

func (h *MsgHandler) HandleSendMessage(c *fiber.Ctx) error {
	var req SendMessageRequest
	if err := c.BodyParser(&req); err != nil {
		return fail(c, fiber.StatusBadRequest, "无效的请求格式")
	}

	if req.Name == "" || req.Content == "" {
		return fail(c, fiber.StatusBadRequest, "name 和 content 不能为空")
	}

	switch req.MsgType {
	case "file":
		return h.sendFile(c, &req)
	case "text", "":
		return h.sendText(c, &req)
	default:
		return fail(c, fiber.StatusBadRequest, "不支持的 msgType")
	}
}

func (h *MsgHandler) sendText(c *fiber.Ctx, req *SendMessageRequest) error {
	content := utils.BuildAtPrefix(req.AtList) + req.Content

	if err := h.clickSessionAndSend(req.Name, content, ""); err != nil {
		logger.Warn().Err(err).Msg("使用 narrator 发送失败，回退到脚本方式")
		ret, err := h.scriptService.CallFuncSync("SendText", []interface{}{req.Name, content})
		if err != nil {
			return fail(c, fiber.StatusInternalServerError, fmt.Sprintf("脚本调用失败: %v", err))
		}
		if ret.Code != 200 {
			return fail(c, fiber.StatusInternalServerError, ret.Message)
		}
		return success(c, ret.Message, ret.Data)
	}

	return success(c, "发送成功", nil)
}

func (h *MsgHandler) sendFile(c *fiber.Ctx, req *SendMessageRequest) error {
	filePath := req.Content

	if utils.IsURL(filePath) {
		downloadPath, err := utils.DownloadFile(filePath, req.Filename)
		if err != nil {
			return fail(c, fiber.StatusBadRequest, fmt.Sprintf("下载文件失败: %v", err))
		}
		defer os.Remove(downloadPath)
		filePath = downloadPath
	}

	if !utils.FileExists(filePath) {
		return fail(c, fiber.StatusBadRequest, fmt.Sprintf("文件不存在: %s", filePath))
	}

	absPath, err := filepath.Abs(filePath)
	if err != nil {
		return fail(c, fiber.StatusInternalServerError, fmt.Sprintf("获取绝对路径失败: %v", err))
	}

	ret, err := h.scriptService.CallFuncSync("SendFile", []interface{}{req.Name, absPath})
	if err != nil {
		return fail(c, fiber.StatusInternalServerError, fmt.Sprintf("脚本调用失败: %v", err))
	}
	if ret.Code != 200 {
		return fail(c, fiber.StatusInternalServerError, ret.Message)
	}
	return success(c, ret.Message, ret.Data)
}

func (h *MsgHandler) clickSessionAndSend(sessionName, content, filePath string) error {
	if err := narrator.ClickSessionByName(sessionName); err != nil {
		return fmt.Errorf("点击会话失败: %w", err)
	}

	var ret *service.AhkResponse
	var err error

	if filePath != "" {
		ret, err = h.scriptService.CallFuncSync("SendFileOnly", []interface{}{filePath})
	} else {
		ret, err = h.scriptService.CallFuncSync("SendMessageOnly", []interface{}{content})
	}

	if err != nil {
		return fmt.Errorf("脚本调用失败: %w", err)
	}
	if ret.Code != 200 {
		return fmt.Errorf("发送失败: %s", ret.Message)
	}
	return nil
}