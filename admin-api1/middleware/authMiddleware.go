package middleware

import (
	"admin-api/api/dao"
	"admin-api/api/entity"
	"admin-api/common/constant"
	"admin-api/common/result"
	"admin-api/common/util"
	"admin-api/pkg/jwt"
	"github.com/gin-gonic/gin"
	"strings"
	"time"
)

func AuthMiddleware() func(c *gin.Context) {
	return func(c *gin.Context) {
		authHeader := c.Request.Header.Get("Authorization")
		if authHeader == "" {
			result.Failed(c, int(result.ApiCode.NOAUTH), result.ApiCode.GetMessage(result.ApiCode.NOAUTH), nil)
			c.Abort()
		}

		parts := strings.SplitN(authHeader, " ", 2)
		if !(len(parts) == 2 && parts[0] == "Bearer") {
			result.Failed(c, int(result.ApiCode.AUTHFORMATERROR), result.ApiCode.GetMessage(result.ApiCode.AUTHFORMATERROR), nil)
			c.Abort()
			return
		}
		var token = parts[1]
		jwtAdmin, err := jwt.ValidateToken(token)
		if err != nil {
			result.Failed(c, int(result.ApiCode.AUTHFORMATERROR), "token无效", nil)
			c.Abort()
			return
		}
		c.Set(constant.ContextKeyUserObj, jwtAdmin)
		c.Next()
	}
}

// 操作日志中间件
func LogMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		method := strings.ToLower(c.Request.Method)
		sysAdmin, err := jwt.GetAdmin(c)
		if err != nil {
			// 如果无法获取用户信息，则不记录操作日志
			c.Next()
			return
		}
		if method != "get" {
			log := entity.SysOperationLog{
				AdminId:    sysAdmin.ID,
				Username:   sysAdmin.Username,
				Method:     method,
				Ip:         c.ClientIP(),
				Url:        c.Request.URL.Path,
				CreateTime: util.HTime{Time: time.Now()},
			}
			dao.CreateSysOperationLog(log)
		}
	}
}
