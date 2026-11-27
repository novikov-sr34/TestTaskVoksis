package service

import (
	"context"
	"errors"
	"fmt"
	"io"
	"path/filepath"
	"strings"

	"fss/internal/model"
)

var ErrNotFound = model.ErrNotFound
var ErrFileMissing = errors.New("file not found on disk")

type Repository interface {
	List(context.Context) ([]model.File, error)
	CreateBatch(context.Context, []model.File) error
	Find(context.Context, int64) (model.File, error)
	Delete(context.Context, int64) error
}

type Storage interface {
	Save(io.Reader) (string, int64, string, error)
	Open(string) (io.ReadSeekCloser, error)
	Delete(string) error
}

type Upload struct {
	Name string
	Open func() (io.ReadCloser, error)
}

type Download struct {
	File     io.ReadSeekCloser
	Name     string
	MimeType string
}

type Files struct {
	repo    Repository
	storage Storage
}

func New(repo Repository, storage Storage) *Files { return &Files{repo: repo, storage: storage} }

func (s *Files) List(ctx context.Context) ([]model.File, error) { return s.repo.List(ctx) }

func SafeName(name string) string {
	name = strings.ReplaceAll(name, "\\", "/")
	name = filepath.Base(name)
	name = strings.TrimSpace(strings.Map(func(r rune) rune {
		if r < 32 || r == 127 {
			return -1
		}
		return r
	}, name))
	if name == "" || name == "." || name == ".." {
		return "file"
	}
	return name
}

func (s *Files) Upload(ctx context.Context, uploads []Upload) ([]model.File, error) {
	files := make([]model.File, 0, len(uploads))
	stored := make([]string, 0, len(uploads))
	committed := false
	defer func() {
		if !committed {
			for _, name := range stored {
				_ = s.storage.Delete(name)
			}
		}
	}()
	for _, upload := range uploads {
		input, err := upload.Open()
		if err != nil {
			return nil, fmt.Errorf("open uploaded file: %w", err)
		}
		name, size, mime, saveErr := s.storage.Save(input)
		closeErr := input.Close()
		if saveErr != nil {
			return nil, fmt.Errorf("save file: %w", saveErr)
		}
		stored = append(stored, name)
		if closeErr != nil {
			return nil, fmt.Errorf("close uploaded file: %w", closeErr)
		}
		files = append(files, model.File{FileName: SafeName(upload.Name), FileSize: size, MimeType: mime, StoredName: name})
	}
	if err := s.repo.CreateBatch(ctx, files); err != nil {
		return nil, fmt.Errorf("save metadata: %w", err)
	}
	committed = true
	return files, nil
}

func (s *Files) Download(ctx context.Context, id int64) (Download, error) {
	f, err := s.repo.Find(ctx, id)
	if err != nil {
		return Download{}, err
	}
	file, err := s.storage.Open(f.StoredName)
	if errors.Is(err, model.ErrNotFound) {
		return Download{}, ErrFileMissing
	}
	if err != nil {
		return Download{}, err
	}
	return Download{File: file, Name: f.FileName, MimeType: f.MimeType}, nil
}

func (s *Files) Delete(ctx context.Context, ids []int64) []model.DeleteResult {
	results := make([]model.DeleteResult, 0, len(ids))
	for _, id := range ids {
		result := model.DeleteResult{ID: id}
		if id <= 0 {
			result.Error = "Invalid ID"
			results = append(results, result)
			continue
		}
		f, err := s.repo.Find(ctx, id)
		if errors.Is(err, model.ErrNotFound) {
			result.Error = "File not found"
		} else if err != nil {
			result.Error = "Could not find file"
		} else {
			err = s.storage.Delete(f.StoredName)
			if err != nil && !errors.Is(err, model.ErrNotFound) {
				result.Error = "Could not remove file from disk"
			} else {
				if errors.Is(err, model.ErrNotFound) {
					result.Error = "File not found on disk"
				}
				if err := s.repo.Delete(ctx, id); err != nil {
					result.Error = "Could not remove metadata"
				}
			}
		}
		results = append(results, result)
	}
	return results
}
