package middleware

import (
	"backend/utils"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
)

// JWTAuthMiddleware JWT鉴权中间件
func JWTAuthMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		// 1. 获取 Authorization 请求头
		authHeader := c.GetHeader("Authorization")
		if authHeader == "" {
			c.JSON(http.StatusUnauthorized, gin.H{
				"error": "未提供 token",
			})
			c.Abort()
			return
		}

		// 2. 格式必须是 Bearer token
		parts := strings.SplitN(authHeader, " ", 2)
		if len(parts) != 2 || parts[0] != "Bearer" {
			c.JSON(http.StatusUnauthorized, gin.H{
				"error": "token 格式错误",
			})
			c.Abort()
			return
		}

		// 3. 解析 token
		claims, err := utils.ParseToken(parts[1])
		if err != nil {
			c.JSON(http.StatusUnauthorized, gin.H{
				"error": "无效或过期 token",
			})
			c.Abort()
			return
		}

		// 4. 把用户信息存到上下文
		c.Set("userID", claims.UserID)
		c.Set("username", claims.Username)

		// 5. 放行
		c.Next()
	}
}
