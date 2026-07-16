package main

import (
	"log"

	"xiaoyi-backend/config"
	"xiaoyi-backend/internal/handler"
	"xiaoyi-backend/internal/middleware"
	"xiaoyi-backend/internal/store"

	"github.com/gin-gonic/gin"
)

func main() {
	config.Load()

	s := store.New()
	h := handler.New(s)

	r := gin.Default()

	r.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{"status": "ok"})
	})

	api := r.Group("/api/v1")
	api.Use(middleware.Auth(s))
	{
		api.POST("/chat/send", h.SendMessage)
		api.GET("/chat/history", h.GetHistory)
		api.GET("/conversations", h.ListConversations)
		api.DELETE("/conversation", h.DeleteConversation)
	}

	log.Printf("小易 AI 服务启动 → http://localhost:%s", config.ServerPort)
	if err := r.Run(":" + config.ServerPort); err != nil {
		log.Fatalf("启动失败: %v", err)
	}
}
