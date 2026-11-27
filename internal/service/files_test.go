package service_test

import (
	"context"
	"errors"
	"io"
	"os"
	"strings"
	"testing"

	"fss/internal/model"
	"fss/internal/repository/filesystem"
	"fss/internal/service"
)

type failingRepository struct{}

func (failingRepository) List(context.Context) ([]model.File, error) { return nil, nil }
func (failingRepository) CreateBatch(context.Context, []model.File) error {
	return errors.New("database unavailable")
}
func (failingRepository) Find(context.Context, int64) (model.File, error) {
	return model.File{}, model.ErrNotFound
}
func (failingRepository) Delete(context.Context, int64) error { return nil }

func TestUploadRemovesFilesWhenMetadataFails(t *testing.T) {
	dir := t.TempDir()
	svc := service.New(failingRepository{}, filesystem.New(dir))
	_, err := svc.Upload(context.Background(), []service.Upload{{
		Name: "report.txt",
		Open: func() (io.ReadCloser, error) { return io.NopCloser(strings.NewReader("contents")), nil },
	}})
	if err == nil {
		t.Fatal("expected metadata error")
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 0 {
		t.Fatalf("upload left %d files after failure", len(entries))
	}
}
