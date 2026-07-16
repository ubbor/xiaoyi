package middleware

import (
	"net/http"

	"xiaoyi-backend/internal/store"

	"github.com/gin-gonic/gin"
)

const CtxUserID = "user_id"

// Auth 提取用户 openid 并获取/创建用户
func Auth(store *store.Store) gin.HandlerFunc {
	return func(c *gin.Context) {
		openid := c.GetHeader("x-wx-openid")
		if openid == "" {
			openid = "dev-openid-default"
		}

		userID, err := store.GetOrCreateUser(openid)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"code": -1, "msg": "server error"})
			c.Abort()
			return
		}
		c.Set(CtxUserID, userID)
		c.Next()
	}
}

// GetUserID 从上下文获取用户 ID
func GetUserID(c *gin.Context) uint64 {
	id, _ := c.Get(CtxUserID)
	if v, ok := id.(uint64); ok {
		return v
	}
	return 0
}
