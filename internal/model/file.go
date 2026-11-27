package model

import (
	"errors"
	"time"
)

var ErrNotFound = errors.New("file not found")

type File struct {
	ID         int64     `json:"id"`
	FileName   string    `json:"fileName"`
	FileSize   int64     `json:"fileSize"`
	UploadDate time.Time `json:"uploadDate"`
	MimeType   string    `json:"mimeType"`
	StoredName string    `json:"-"`
}

type DeleteResult struct {
	ID    int64  `json:"id"`
	Error string `json:"error,omitempty"`
}
