package service

import (
	"log/slog"
	"mime/multipart"

	"github.com/SemenShakhray/doc-cache/internal/config"
	"github.com/SemenShakhray/doc-cache/internal/delivery/handlers"
	"github.com/SemenShakhray/doc-cache/internal/models"
	"github.com/SemenShakhray/doc-cache/internal/repository/cache"
	"github.com/google/uuid"
)

type Service struct {
	repo  Repositorer
	cache *cache.Cache
	cfg   *config.Config
	log   *slog.Logger
}

func NewService(repo Repositorer, cache *cache.Cache, cfg *config.Config, log *slog.Logger) handlers.Servicer {
	return &Service{
		repo:  repo,
		cache: cache,
		cfg:   cfg,
		log:   log,
	}
}

type Repositorer interface {
	Close() error
	RegisterUser(login string, passHash []byte) error
	GetUserPassword(login string) ([]byte, error)
	UploadDoc(meta models.InfoDocument, fileHeader *multipart.FileHeader, cfg *config.Config) error
	GetListDocs(queryParams models.DocsQuery) ([]models.InfoDocument, error)
	GetDoc(id uuid.UUID) (models.InfoDocument, error)
	DeleteDoc(id uuid.UUID) error
	SaveFileToDisk(cfg *config.Config, doc *models.InfoDocument) error
	DeleteFileByName(filename string, cfg *config.Config) error
}
