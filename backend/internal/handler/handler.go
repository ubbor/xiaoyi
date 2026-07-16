package handler

import (
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"strconv"
	"time"

	"xiaoyi-backend/internal/middleware"
	"xiaoyi-backend/internal/service"
	"xiaoyi-backend/internal/store"

	"github.com/gin-gonic/gin"
)

type Handler struct {
	chatSvc *service.ChatService
}

func New(s *store.Store) *Handler {
	return &Handler{
		chatSvc: service.NewChatService(s),
	}
}

// SendMessage 发送消息（SSE 流式返回）
func (h *Handler) SendMessage(c *gin.Context) {
	userID := middleware.GetUserID(c)

	var req struct {
		ConversationID uint64 `json:"conversation_id"`
		Message        string `json:"message"`
	}
	if err := c.ShouldBindJSON(&req); err != nil || req.Message == "" {
		c.JSON(http.StatusBadRequest, gin.H{"code": -1, "msg": "message is required"})
		return
	}

	result, err := h.chatSvc.SendMessage(userID, req.ConversationID, req.Message)
	if err != nil {
		log.Printf("[ERROR] SendMessage failed: %v", err)
		c.JSON(http.StatusInternalServerError, gin.H{"code": -1, "msg": err.Error()})
		return
	}

	c.Header("Content-Type", "text/event-stream")
	c.Header("Cache-Control", "no-cache")
	c.Header("Connection", "keep-alive")
	c.Header("X-Accel-Buffering", "no")

	fmt.Fprintf(c.Writer, "data: {\"type\":\"start\",\"conversation_id\":%d}\n\n", result.ConversationID)
	c.Writer.Flush()

	for {
		select {
		case content, ok := <-result.ContentCh:
			if !ok {
				fmt.Fprintf(c.Writer, "data: {\"type\":\"done\",\"conversation_id\":%d}\n\n", result.ConversationID)
				c.Writer.Flush()
				return
			}
			data, _ := json.Marshal(map[string]interface{}{
				"type":    "delta",
				"content": content,
			})
			fmt.Fprintf(c.Writer, "data: %s\n\n", string(data))
			c.Writer.Flush()
		case err := <-result.ErrCh:
			if err != nil {
				fmt.Fprintf(c.Writer, "data: {\"type\":\"error\",\"msg\":\"%s\"}\n\n", err.Error())
				c.Writer.Flush()
			}
			return
		}
	}
}

// GetHistory 获取对话消息历史
func (h *Handler) GetHistory(c *gin.Context) {
	userID := middleware.GetUserID(c)
	convID, err := strconv.ParseUint(c.Query("conversation_id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": -1, "msg": "conversation_id required"})
		return
	}

	msgs, err := h.chatSvc.GetHistory(convID, userID)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"code": -1, "msg": err.Error()})
		return
	}

	type msgResp struct {
		Role      string `json:"role"`
		Content   string `json:"content"`
		CreatedAt string `json:"created_at"`
	}
	list := make([]msgResp, len(msgs))
	for i, m := range msgs {
		list[i] = msgResp{
			Role:      m.Role,
			Content:   m.Content,
			CreatedAt: m.CreatedAt.Format(time.DateTime),
		}
	}
	c.JSON(http.StatusOK, gin.H{"code": 0, "data": gin.H{"list": list}})
}

// ListConversations 获取历史对话列表
func (h *Handler) ListConversations(c *gin.Context) {
	userID := middleware.GetUserID(c)
	convs := h.chatSvc.ListConversations(userID)

	type convItem struct {
		ID           uint64 `json:"id"`
		Title        string `json:"title"`
		MessageCount int    `json:"message_count"`
		CreatedAt    string `json:"created_at"`
	}

	list := make([]convItem, len(convs))
	for i, c := range convs {
		msgs, _ := h.chatSvc.GetHistory(c.ID, userID)
		msgCount := 0
		if msgs != nil {
			msgCount = len(msgs)
		}
		list[i] = convItem{
			ID:           c.ID,
			Title:        c.Title,
			MessageCount: msgCount,
			CreatedAt:    c.CreatedAt.Format(time.DateTime),
		}
	}
	c.JSON(http.StatusOK, gin.H{"code": 0, "data": gin.H{"list": list}})
}

// DeleteConversation 删除对话
func (h *Handler) DeleteConversation(c *gin.Context) {
	userID := middleware.GetUserID(c)

	var req struct {
		ConversationID uint64 `json:"conversation_id"`
	}
	body, _ := io.ReadAll(c.Request.Body)
	json.Unmarshal(body, &req)

	if req.ConversationID == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"code": -1, "msg": "conversation_id required"})
		return
	}

	h.chatSvc.DeleteConversation(req.ConversationID, userID)
	c.JSON(http.StatusOK, gin.H{"code": 0, "msg": "ok"})
}
