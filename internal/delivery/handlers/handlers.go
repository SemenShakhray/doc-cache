package handlers

import (
	"context"
	"log/slog"
	"mime/multipart"

	"github.com/SemenShakhray/doc-cache/internal/config"
	"github.com/SemenShakhray/doc-cache/internal/models"
	"github.com/google/uuid"
)

type Handler struct {
	service Servicer
	cfg     *config.Config
	log     *slog.Logger
}

func NewHandler(serv Servicer, log *slog.Logger, cfg *config.Config) Handler {
	return Handler{
		service: serv,
		log:     log,
		cfg:     cfg,
	}
}

type Servicer interface {
	RegisterUser(ctx context.Context, req models.RegisterRequest) error
	LoginUser(ctx context.Context, req models.AuthRequest) (string, error)
	LogoutUser(ctx context.Context, token string) error
	UploadDoc(ctx context.Context, meta models.InfoDocument, fileHeader *multipart.FileHeader, login string) error
	GetListDocs(ctx context.Context, queryParams models.DocsQuery) ([]models.InfoDocument, error)
	GetDoc(ctx context.Context, id uuid.UUID, login string) (*models.InfoDocument, error)
	DeleteDoc(ctx context.Context, id uuid.UUID, login string) error
}
