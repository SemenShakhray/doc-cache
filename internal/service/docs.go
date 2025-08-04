package service

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"mime/multipart"

	"github.com/SemenShakhray/doc-cache/internal/models"
	"github.com/SemenShakhray/doc-cache/utils/logger/sl"
	"github.com/google/uuid"
)

func (s *Service) UploadDoc(ctx context.Context, meta models.InfoDocument, fileHeader *multipart.FileHeader, login string) error {
	err := s.cache.InvalidateLoginDocsCache(ctx, login)
	if err != nil {
		s.log.Error("failed to invalidate login docs cache", sl.Err(err))

		return fmt.Errorf("failed to invalidate login docs cache: %w", err)
	}

	return s.repo.UploadDoc(meta, fileHeader, s.cfg)
}

func (s *Service) GetListDocs(ctx context.Context, queryParams models.DocsQuery) ([]models.InfoDocument, error) {
	cacheKeys, err := GenerateListDocsCacheKey(queryParams)
	if err != nil {
		s.log.Error("failed to generate cache key", sl.Err(err))

		return nil, fmt.Errorf("failed to generate cache key: %w", err)
	}

	cached, err := s.cache.GetCache(ctx, cacheKeys)
	if err == nil {
		var docs []models.InfoDocument
		err = json.Unmarshal([]byte(cached), &docs)
		if err != nil {
			return nil, fmt.Errorf("failed to unmarshal docs: %w", err)
		}

		return docs, nil
	}

	docs, err := s.repo.GetListDocs(queryParams)
	if err != nil {
		return nil, err
	}

	if cached == "" {
		data, err := json.Marshal(docs)
		if err != nil {
			return nil, fmt.Errorf("failed to marshal docs: %w", err)
		}
		err = s.cache.SetCache(ctx, cacheKeys, string(data), s.cfg.Cache.TTL)
		if err != nil {
			return nil, fmt.Errorf("failed to set cache: %w", err)
		}
	}
	return docs, nil
}

func (s *Service) GetDoc(ctx context.Context, id uuid.UUID, login string) (*models.InfoDocument, error) {
	doc, err := s.GetOrAddCacheDoc(ctx, id, login)
	if err != nil {

		return nil, err
	}

	if !doc.File {
		return &doc, nil
	}

	err = s.repo.SaveFileToDisk(s.cfg, &doc)
	if err != nil {
		return nil, err
	}

	return &doc, nil
}

func (s *Service) DeleteDoc(ctx context.Context, id uuid.UUID, login string) error {

	doc, err := s.GetDoc(ctx, id, login)
	if err != nil {
		return err
	}
	
	err = s.repo.DeleteFileByName(doc.Name, s.cfg)
	if err != nil {
		return err
	}

	err = s.repo.DeleteDoc(id)
	if err != nil {
		return err
	}

	err = s.cache.InvalidateLoginDocsCache(ctx, login)
	if err != nil {
		s.log.Error("failed to invalidate login docs cache", sl.Err(err))

		return fmt.Errorf("failed to invalidate login docs cache: %w", err)
	}
	return nil
}

func (s *Service) GetOrAddCacheDoc(ctx context.Context, id uuid.UUID, login string) (models.InfoDocument, error) {
	cacheKey := GenerateDocCacheKey(id, login)

	cachedDoc, err := s.cache.GetFromCache(ctx, cacheKey)
	if err != nil {
		s.log.Error("failed to get from cache", sl.Err(err))

		return models.InfoDocument{}, err
	}
	if cachedDoc != nil {
		return *cachedDoc, nil
	}

	doc, err := s.repo.GetDoc(id)
	if err != nil {
		return models.InfoDocument{}, err
	}

	err = s.cache.CacheDocument(ctx, cacheKey, &doc, s.cfg.Cache.TTL)
	if err != nil {
		s.log.Error("failed to cache document", sl.Err(err))

		return models.InfoDocument{}, err
	}

	return doc, nil
}

func GenerateDocCacheKey(id uuid.UUID, login string) string {
	hash := sha256.Sum256(id[:])

	return fmt.Sprintf("doc:%s:%s", login, hex.EncodeToString(hash[:]))
}

func GenerateListDocsCacheKey(q models.DocsQuery) (string, error) {
	data, err := json.Marshal(q)
	if err != nil {
		return "", err
	}
	hash := sha256.Sum256(data)
	return fmt.Sprintf("docs:%s:%s", q.Login, hex.EncodeToString(hash[:])), nil
}
