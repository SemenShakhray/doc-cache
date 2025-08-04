package postgres

import (
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"mime/multipart"
	"os"
	"path/filepath"
	"strings"

	"github.com/SemenShakhray/doc-cache/internal/config"
	"github.com/SemenShakhray/doc-cache/internal/models"
	"github.com/SemenShakhray/doc-cache/utils/logger/sl"
	"github.com/google/uuid"

	"github.com/lib/pq"
)

func (r *Repository) UploadDoc(meta models.InfoDocument, fileHeader *multipart.FileHeader, cfg *config.Config) error {

	err := r.SaveFile(fileHeader, cfg)
	if err != nil {
		return err
	}
	uniqueName := r.uniqueFilename(filepath.Base(fileHeader.Filename), cfg.UploadDir)
	r.log.Debug("file uploaded", slog.String("unique_name", uniqueName))
	meta.Name = uniqueName

	r.log.Debug("file uploaded", slog.String("name", meta.Name))

	query := "INSERT INTO documents (name, mime, public, file, grant_list,json_data) VALUES ($1, $2, $3, $4, $5, $6)"

	var grantList interface{}

	if meta.Grant != nil {
		grantList = pq.Array(meta.Grant)
	} else {
		grantList = pq.Array([]string{})
	}

	jsonBytes, err := json.Marshal(meta.JsonData)
	if err != nil {
		r.log.Error("marshal json data", sl.Err(err))

		return fmt.Errorf("marshal json data: %w", err)
	}

	res, err := r.DB.Exec(query, meta.Name, meta.Mime, meta.Public, meta.File, grantList, jsonBytes)
	if err != nil {
		r.log.Error("upload doc", sl.Err(err))

		return fmt.Errorf("upload doc: %w", err)
	}

	n, err := res.RowsAffected()
	if err != nil {
		r.log.Error("rows affected", sl.Err(err))

		return fmt.Errorf("rows affected: %w", err)
	}

	if n == 0 {
		r.log.Warn("no rows affected")

		return fmt.Errorf("no rows affected")
	}

	return nil
}

func (r *Repository) GetListDocs(queryParams models.DocsQuery) ([]models.InfoDocument, error) {
	var query strings.Builder
	var args []interface{}
	query.WriteString(`
        SELECT doc_id, name, mime, file, public, created_at, grant_list
        FROM documents
        WHERE (public = true OR $1 = ANY(grant_list))
    `)
	args = append(args, queryParams.Login)
	idx := 2

	var allowedFilters = map[string]bool{
		"mime":       true,
		"name":       true,
		"public":     true,
		"grant_list": true,
		"file":       true,
	}

	if queryParams.FilterKey != "" && queryParams.FilterValue != "" {
		if !allowedFilters[queryParams.FilterKey] {
			r.log.Warn("unsupported filter key", slog.String("key", queryParams.FilterKey))

			return nil, fmt.Errorf("unsupported filter key: %s", queryParams.FilterKey)
		}
		query.WriteString(fmt.Sprintf(" AND %s = $%d", queryParams.FilterKey, idx))
		args = append(args, queryParams.FilterValue)
		idx++
	}

	query.WriteString(fmt.Sprintf(" ORDER BY name, created_at DESC LIMIT $%d", idx))
	args = append(args, queryParams.Limit)

	rows, err := r.DB.Query(query.String(), args...)
	if err != nil {
		r.log.Error("fail to get docs", sl.Err(err))

		return nil, fmt.Errorf("fail to get docs: %w", err)
	}
	defer rows.Close()

	var docs []models.InfoDocument
	for rows.Next() {
		var d models.InfoDocument
		if err := rows.Scan(
			&d.ID,
			&d.Name,
			&d.Mime,
			&d.File,
			&d.Public,
			&d.Created,
			pq.Array(&d.Grant),
		); err != nil {
			r.log.Error("fail to scan doc", sl.Err(err))

			return nil, fmt.Errorf("fail to scan doc: %w", err)
		}
		docs = append(docs, d)
	}

	if err := rows.Err(); err != nil {
		r.log.Error("rows error", sl.Err(err))

		return nil, err
	}

	return docs, nil
}

func (r *Repository) GetDoc(id uuid.UUID) (models.InfoDocument, error) {
	query := `
	SELECT 
		doc_id,
		name,
		file,
		public,
		mime,
		grant_list,
		json_data,
		created_at
	FROM documents
	WHERE doc_id = $1
	`

	var doc models.InfoDocument
	var jsonData []byte

	err := r.DB.QueryRow(query, id).Scan(
		&doc.ID,
		&doc.Name,
		&doc.File,
		&doc.Public,
		&doc.Mime,
		pq.Array(&doc.Grant),
		&jsonData,
		&doc.Created,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return models.InfoDocument{}, nil
		}

		r.log.Error("query document", sl.Err(err))
		return models.InfoDocument{}, fmt.Errorf("query document: %w", err)
	}

	if err := json.Unmarshal(jsonData, &doc.JsonData); err != nil {
		r.log.Error("decode json_data", sl.Err(err))
		return models.InfoDocument{}, fmt.Errorf("decode json_data: %w", err)
	}

	return doc, nil
}

func (r *Repository) DeleteDoc(id uuid.UUID) error {
	query := "DELETE FROM documents WHERE doc_id = $1"

	row, err := r.DB.Exec(query, id)
	if err != nil {

		r.log.Error("delete document", sl.Err(err))
		return fmt.Errorf("delete document: %w", err)
	}

	n, err := row.RowsAffected()
	if err != nil {
		r.log.Error("failed to get rows affected", sl.Err(err))

		return fmt.Errorf("failed to get rows affected: %w", err)
	}

	if n == 0 {
		r.log.Warn("document don't delete", slog.Any("id", id))
	}

	return nil
}

func (r *Repository) SaveFile(fileHeader *multipart.FileHeader, cfg *config.Config) error {
	fileName := filepath.Base(fileHeader.Filename)
	r.log.Debug("file uploaded", slog.String("name", fileName))

	unique_name := r.uniqueFilename(fileName, cfg.UploadDir)
	r.log.Debug("file uploaded", slog.String("unique_name", unique_name))

	err := os.MkdirAll(cfg.UploadDir, 0755)
	if err != nil {
		r.log.Error("mkdir", sl.Err(err))

		return fmt.Errorf("mkdir: %w", err)
	}

	src, err := fileHeader.Open()
	if err != nil {
		r.log.Error("open file", sl.Err(err))

		return fmt.Errorf("open file: %w", err)
	}
	defer src.Close()

	dst := filepath.Join(cfg.UploadDir, unique_name)

	dstFile, err := os.Create(dst)
	if err != nil {
		r.log.Error("create file", sl.Err(err))

		return fmt.Errorf("create file: %w", err)
	}
	defer dstFile.Close()

	_, err = io.Copy(dstFile, src)
	if err != nil {
		r.log.Error("copy file", sl.Err(err))

		return fmt.Errorf("copy file: %w", err)
	}

	return nil
}

func (r *Repository) uniqueFilename(filename, dir string) string {
	dst := filepath.Join(dir, filename)
	r.log.Debug("file uploaded", slog.String("dst", dst))

	if _, err := os.Stat(dst); os.IsNotExist(err) {
		return filename
	}

	ext := filepath.Ext(filename)
	name := strings.TrimSuffix(filename, ext)
	for i := 1; ; i++ {
		newName := fmt.Sprintf("%s(%d)%s", name, i, ext)
		newPath := filepath.Join(dir, newName)
		if _, err := os.Stat(newPath); os.IsNotExist(err) {
			return newName
		}
	}
}

func (r *Repository) SaveFileToDisk(cfg *config.Config, doc *models.InfoDocument) error {
	if !doc.File {
		return errors.New("document is not a file")
	}

	srcPath := filepath.Join(cfg.UploadDir, doc.Name)
	dstPath := filepath.Join(cfg.DownloadDir, doc.Name)

	if err := os.MkdirAll(cfg.DownloadDir, 0755); err != nil {
		return fmt.Errorf("mkdir: %w", err)
	}

	srcFile, err := os.Open(srcPath)
	if err != nil {
		r.log.Error("open source file", slog.String("file", srcPath), sl.Err(err))

		return fmt.Errorf("open source file: %w", err)
	}
	defer srcFile.Close()

	dstFile, err := os.Create(dstPath)
	if err != nil {
		r.log.Error("create destination file", slog.String("file", dstPath), sl.Err(err))

		return fmt.Errorf("create destination file: %w", err)
	}
	defer dstFile.Close()

	_, err = io.Copy(dstFile, srcFile)
	if err != nil {
		return fmt.Errorf("copy file content: %w", err)
	}

	return nil
}

func (r *Repository) DeleteFileByName(filename string, cfg *config.Config) error {
	filePath := filepath.Join(cfg.UploadDir, filename)

	if _, err := os.Stat(filePath); os.IsNotExist(err) {
		r.log.Warn("file not found", slog.String("filename", filename))

		return fmt.Errorf("file not found")
	}

	if err := os.Remove(filePath); err != nil {
		r.log.Error("failed to delete file", sl.Err(err))

		return fmt.Errorf("failed to delete file: %w", err)
	}

	r.log.Info("File deleted successfully",
		"filename", filename,
		"path", filePath)

	return nil
}
