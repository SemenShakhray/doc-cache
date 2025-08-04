package router

import (
	"github.com/SemenShakhray/doc-cache/internal/config"
	"github.com/SemenShakhray/doc-cache/internal/delivery/handlers"
	"github.com/SemenShakhray/doc-cache/internal/delivery/middleware"
	"github.com/SemenShakhray/doc-cache/internal/repository/cache"
	"github.com/gin-gonic/gin"
)

func NewRouter(h *handlers.Handler, cfg *config.Config, cache *cache.Cache) *gin.Engine {
	r := gin.Default()
	group := r.Group("/api")

	group.POST("/register", h.RegisterUser)
	group.POST("/auth", h.LoginUser)
	group.DELETE("/auth/:token", h.LogoutUser)
	group.POST("docs", middleware.AuthMiddleware(cfg, cache), h.UploadDoc)
	group.GET("docs", middleware.AuthMiddleware(cfg, cache), h.GetListDocs)
	group.GET("docs/:id", middleware.AuthMiddleware(cfg, cache), h.GetDoc)
	group.DELETE("docs/:id", middleware.AuthMiddleware(cfg, cache), h.DeleteDoc)

	return r
}
