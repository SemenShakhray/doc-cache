package middleware

import (
	"encoding/json"
	"strings"

	"github.com/SemenShakhray/doc-cache/internal/config"
	"github.com/SemenShakhray/doc-cache/internal/models"
	"github.com/SemenShakhray/doc-cache/internal/repository/cache"
	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
)

func AuthMiddleware(cfg *config.Config, cache *cache.Cache) gin.HandlerFunc {
	return func(c *gin.Context) {
		var tokenStr string

		authHeader := c.GetHeader("Authorization")
		if strings.HasPrefix(authHeader, "Bearer ") {
			tokenStr = strings.TrimPrefix(authHeader, "Bearer ")
		} else {
			contentType := c.ContentType()
			if strings.HasPrefix(contentType, "multipart/form-data") {
				metaStr := c.PostForm("meta")
				if metaStr != "" {
					var meta struct {
						Token string `json:"token"`
					}
					if err := json.Unmarshal([]byte(metaStr), &meta); err == nil {
						tokenStr = meta.Token
					}
				}
			}
		}

		if tokenStr == "" {
			c.AbortWithStatusJSON(401,
				models.APIResponse{Error: &models.APIError{Code: 401, Text: "unauthorized"}})
			return
		}

		token, err := jwt.Parse(tokenStr, func(token *jwt.Token) (interface{}, error) {
			if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
				return nil, jwt.ErrSignatureInvalid
			}
			return []byte(cfg.Auth.TokenSecret), nil
		})
		if err != nil || !token.Valid {
			c.AbortWithStatusJSON(401,
				models.APIResponse{Error: &models.APIError{Code: 401, Text: "invalid token"}})
			return
		}

		isValid, err := cache.IsTokenValid(c, tokenStr)
		if err != nil || !isValid {
			c.AbortWithStatusJSON(401,
				models.APIResponse{Error: &models.APIError{Code: 401, Text: "invalid token"}})
			return
		}

		claims, ok := token.Claims.(jwt.MapClaims)
		if !ok {
			c.AbortWithStatusJSON(401,
				models.APIResponse{Error: &models.APIError{Code: 401, Text: "invalid claims into token"}})
			return
		}

		loginRaw, ok := claims["login"]
		if !ok {
			c.AbortWithStatusJSON(401,
				models.APIResponse{Error: &models.APIError{Code: 401, Text: "login not found in claims"}})
			return
		}

		login, ok := loginRaw.(string)
		if !ok {
			c.AbortWithStatusJSON(401,
				models.APIResponse{Error: &models.APIError{Code: 401, Text: "login not string"}})
			return
		}

		c.Set("login", login)
		c.Set("token", tokenStr)
		c.Next()
	}
}
