package cache

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/SemenShakhray/doc-cache/internal/models"
	"github.com/redis/go-redis/v9"
)

func (c *Cache) InvalidateLoginDocsCache(ctx context.Context, login string) error {
	pattern := fmt.Sprintf("docs:%s:*", login)

	keys, err := c.Client.Keys(ctx, pattern).Result()
	if err != nil {
		return err
	}

	if len(keys) > 0 {
		if err := c.Client.Del(ctx, keys...).Err(); err != nil {
			return err
		}
	}

	return nil
}

func (c *Cache) GetCache(ctx context.Context, key string) (string, error) {
	return c.Client.Get(ctx, key).Result()
}

func (c *Cache) SetCache(ctx context.Context, key string, value string, ttl time.Duration) error {
	return c.Client.Set(ctx, key, value, ttl).Err()
}

func (c *Cache) GetFromCache(ctx context.Context, key string) (*models.InfoDocument, error) {
	val, err := c.GetCache(ctx, key)
	if err != nil {
		if errors.Is(err, redis.Nil) {
			return nil, nil
		}
		return nil, fmt.Errorf("redis get error: %w", err)
	}

	var doc models.InfoDocument
	if err := json.Unmarshal([]byte(val), &doc); err != nil {
		return nil, fmt.Errorf("json unmarshal error: %w", err)
	}

	return &doc, nil
}

func (c *Cache) CacheDocument(ctx context.Context, key string, doc *models.InfoDocument, ttl time.Duration) error {
	if doc.File {
		doc = &models.InfoDocument{
			ID:       doc.ID,
			Name:     doc.Name,
			File:     true,
			Public:   doc.Public,
			Mime:     doc.Mime,
			Grant:    doc.Grant,
			JsonData: doc.JsonData,
			Created:  doc.Created,
		}
	}

	jsonData, err := json.Marshal(doc)
	if err != nil {
		return err
	}

	return c.SetCache(ctx, key, string(jsonData), ttl)
}
