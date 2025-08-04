package handlers

import (
	"encoding/json"
	"log/slog"
	"strconv"
	"strings"

	"github.com/SemenShakhray/doc-cache/internal/models"
	"github.com/SemenShakhray/doc-cache/utils/logger/sl"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

func (h *Handler) UploadDoc(c *gin.Context) {
	login, _ := c.Get("login")

	metaStr := c.PostForm("meta")
	if metaStr == "" {
		h.log.Warn("empty meta")

		c.JSON(400,
			models.APIResponse{Error: &models.APIError{Code: 400, Text: "Empty meta"}})
		return
	}

	var meta models.InfoDocument
	if err := json.Unmarshal([]byte(metaStr), &meta); err != nil {
		h.log.Error("invalid meta JSON", sl.Err(err))

		c.JSON(400,
			models.APIResponse{Error: &models.APIError{Code: 400, Text: "Invalid meta JSON"}})
		return
	}

	if meta.Name == "" || meta.Mime == "" {
		c.JSON(400,
			models.APIResponse{Error: &models.APIError{Code: 400, Text: "Invalid meta"}})
		return
	}

	jsonStr := c.PostForm("json")
	if jsonStr != "" {
		var jsonData map[string]interface{}
		if err := json.Unmarshal([]byte(jsonStr), &jsonData); err != nil {
			h.log.Error("invalid json field", sl.Err(err))

			c.JSON(400, models.APIResponse{Error: &models.APIError{Code: 400, Text: "Invalid json field"}})
			return
		}
		meta.JsonData = jsonData
	}

	fileHeader, err := c.FormFile("file")
	if err != nil {
		c.JSON(400,
			models.APIResponse{Error: &models.APIError{Code: 400, Text: "No file"}})
		return
	}

	if !meta.File {
		if !strings.Contains(meta.Mime, "json") {
			h.log.Warn("invalid mime", slog.String("mime", meta.Mime))

			c.JSON(400, models.APIResponse{Error: &models.APIError{Code: 400, Text: "Invalid mime"}})
			return
		}
	}

	err = h.service.UploadDoc(c, meta, fileHeader, login.(string))
	if err != nil {
		c.JSON(500,
			models.APIResponse{Error: &models.APIError{Code: 500, Text: err.Error()}})
		return
	}

	c.JSON(200, models.APIResponse{
		Data: map[string]interface{}{
			"json": meta.JsonData,
			"file": meta.Name,
		},
	})

	h.log.Info("upload success")
}

func (h *Handler) GetListDocs(c *gin.Context) {
	currentLogin, _ := c.Get("login")

	login := c.Query("login")
	if login == "" {
		login = currentLogin.(string)
	}

	filterKey := c.Query("key")
	filterValue := c.Query("value")
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "10"))

	queryParams := models.DocsQuery{
		Login:       login,
		FilterKey:   filterKey,
		FilterValue: filterValue,
		Limit:       limit,
	}

	docs, err := h.service.GetListDocs(c, queryParams)
	if err != nil {
		c.JSON(500,
			models.APIResponse{Error: &models.APIError{Code: 500, Text: err.Error()}})
		return
	}

	c.JSON(200, models.APIResponse{
		Data: map[string]interface{}{
			"docs": docs,
		},
	})
}

func (h *Handler) GetDoc(c *gin.Context) {
	login, _ := c.Get("login")

	idStr := c.Param("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		h.log.Error("invalid id format", sl.Err(err))

		c.JSON(400, models.APIResponse{Error: &models.APIError{Code: 400, Text: err.Error()}})

		return
	}

	doc, err := h.service.GetDoc(c, id, login.(string))
	if err != nil {
		c.JSON(500,
			models.APIResponse{Error: &models.APIError{Code: 500, Text: err.Error()}})
		return
	}
	if doc != nil {
		c.JSON(200, models.APIResponse{
			Data: *doc,
		})
	}
}

func (h *Handler) DeleteDoc(c *gin.Context) {
	login, _ := c.Get("login")

	idStr := c.Param("id")
	id, err := uuid.Parse(idStr)
	if err != nil {
		h.log.Error("invalid id format", sl.Err(err))

		c.JSON(400, models.APIResponse{Error: &models.APIError{Code: 400, Text: err.Error()}})
		return
	}

	err = h.service.DeleteDoc(c, id, login.(string))
	if err != nil {
		c.JSON(500,
			models.APIResponse{Error: &models.APIError{Code: 500, Text: err.Error()}})
		return
	}

	c.JSON(200, models.APIResponse{
		Response: map[string]interface{}{
			idStr: true,
		},
	},
	)
}
