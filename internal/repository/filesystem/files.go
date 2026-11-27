package filesystem

import (
	"bytes"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"io"
	"net/http"
	"os"
	"path/filepath"

	"fss/internal/model"
)

type Files struct{ dir string }

func New(dir string) *Files { return &Files{dir: dir} }

func (r *Files) Save(input io.Reader) (string, int64, string, error) {
	var random [16]byte
	if _, err := rand.Read(random[:]); err != nil {
		return "", 0, "", err
	}
	stored := hex.EncodeToString(random[:])
	path := filepath.Join(r.dir, stored)
	out, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0640)
	if err != nil {
		return "", 0, "", err
	}
	var sniff [512]byte
	n, readErr := io.ReadFull(input, sniff[:])
	if readErr != nil && readErr != io.EOF && readErr != io.ErrUnexpectedEOF {
		out.Close()
		os.Remove(path)
		return "", 0, "", readErr
	}
	mime := http.DetectContentType(sniff[:n])
	size, copyErr := io.Copy(out, io.MultiReader(bytes.NewReader(sniff[:n]), input))
	closeErr := out.Close()
	if copyErr != nil || closeErr != nil {
		os.Remove(path)
		return "", 0, "", errors.Join(copyErr, closeErr)
	}
	return stored, size, mime, nil
}

func (r *Files) Open(stored string) (io.ReadSeekCloser, error) {
	file, err := os.Open(filepath.Join(r.dir, filepath.Base(stored)))
	if os.IsNotExist(err) {
		return nil, model.ErrNotFound
	}
	return file, err
}

func (r *Files) Delete(stored string) error {
	err := os.Remove(filepath.Join(r.dir, filepath.Base(stored)))
	if os.IsNotExist(err) {
		return model.ErrNotFound
	}
	return err
}
