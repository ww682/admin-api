package jwt

import (
	"admin-api/api/entity"
	"admin-api/common/constant"
	"errors"
	"fmt"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
)

type userStdClaims struct {
	entity.JwtAdmin
	jwt.RegisteredClaims
}

var Secret = []byte("admin-api")
var (
	ErrAbsent  = "token absent"  //令牌不存在
	ErrInvalid = "token invalid" //令牌无效
)

// GenerateToken 根据用户信息生成令牌
func GenerateToken(admin *entity.JwtAdmin) (string, error) {
	expirationTime := time.Now().Add(24 * time.Hour)
	var jwtAdmin = entity.JwtAdmin{
		ID:       admin.ID,
		Username: admin.Username,
		Email:    admin.Email,
		Icon:     admin.Icon,
		Nickname: admin.Nickname,
		Phone:    admin.Phone,
		Note:     admin.Note,
	}
	c := userStdClaims{
		jwtAdmin,
		jwt.RegisteredClaims{
			ExpiresAt: jwt.NewNumericDate(expirationTime),
			Issuer:    "admin-api",
		},
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, c)
	return token.SignedString(Secret)
}

// ValidateToken 解析令牌
func ValidateToken(tokenString string) (*entity.JwtAdmin, error) {
	token, err := jwt.ParseWithClaims(
		tokenString,
		&userStdClaims{}, // 用于接收解析后的声明
		func(token *jwt.Token) (interface{}, error) {
			// 验证签名算法是否为预期的 HS256
			if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
				return nil, fmt.Errorf("unexpected signing method: %v", token.Header["alg"])
			}
			return Secret, nil // 返回密钥用于验证签名
		},
	)
	if tokenString == "" {
		return nil, errors.New(ErrAbsent) // 令牌不存在
	}
	if err != nil {
		return nil, err // 解析失败（如令牌格式错误）
	}
	// 验证令牌有效性并提取声明
	if claims, ok := token.Claims.(*userStdClaims); ok && token.Valid {
		return &claims.JwtAdmin, nil // 验证成功，返回自定义声明
	}
	return nil, errors.New(ErrInvalid) // 令牌无效（如已过期、签名错误）
}

// GetAdminId 获取用户id
func GetAdminId(c *gin.Context) (uint, error) {
	u, exist := c.Get(constant.ContextKeyUserObj)
	if exist == false {
		return 0, errors.New("获取用户id失败")
	}
	admin, ok := u.(*entity.JwtAdmin)
	if ok {
		return admin.ID, nil
	}
	return 0, errors.New("获取用户id失败")
}

// GetAdmin 获取用户信息
func GetAdmin(c *gin.Context) (*entity.JwtAdmin, error) {
	u, exist := c.Get(constant.ContextKeyUserObj)
	if exist == false {
		return nil, errors.New("获取用户信息失败")
	}
	admin, ok := u.(*entity.JwtAdmin)
	if ok {
		return admin, nil
	}
	return nil, errors.New("获取用户信息失败")
}

// GetAdminName 获取用户名
func GetAdminName(g *gin.Context) (string, error) {
	u, exist := g.Get(constant.ContextKeyUserObj)
	if exist == false {
		return strconv.Itoa(0), errors.New("获取用户名失败")
	}
	admin, ok := u.(*entity.JwtAdmin)
	if ok {
		return admin.Username, nil
	}
	return strconv.Itoa(0), errors.New("获取用户名失败")
}
