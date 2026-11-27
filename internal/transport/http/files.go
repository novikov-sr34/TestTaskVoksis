package transport

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"fss/internal/model"
	"fss/internal/service"
	"io"
	"io/fs"
	"net/http"
	"strconv"
	"strings"
	"time"
)

type FileService interface {
	List(context.Context) ([]model.File, error)
	Upload(context.Context, []service.Upload) ([]model.File, error)
	Download(context.Context, int64) (service.Download, error)
	Delete(context.Context, []int64) []model.DeleteResult
}

type handler struct {
	files  FileService
	assets fs.FS
}

func New(files FileService, assets fs.FS) http.Handler {
	h := &handler{files: files, assets: assets}
	mux := http.NewServeMux()
	mux.HandleFunc("GET /", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" {
			http.NotFound(w, r)
			return
		}
		h.asset(w, "web/index.html", "text/html; charset=utf-8")
	})
	mux.HandleFunc("GET /web/style.css", func(w http.ResponseWriter, _ *http.Request) { h.asset(w, "web/style.css", "text/css; charset=utf-8") })
	mux.HandleFunc("GET /web/app.js", func(w http.ResponseWriter, _ *http.Request) {
		h.asset(w, "web/app.js", "text/javascript; charset=utf-8")
	})
	mux.HandleFunc("GET /api/files", h.list)
	mux.HandleFunc("POST /api/files", h.upload)
	mux.HandleFunc("POST /api/files/upload", h.upload)
	mux.HandleFunc("DELETE /api/files", h.delete)
	mux.HandleFunc("GET /api/files/{id}/download", h.download)
	return mux
}

func (h *handler) asset(w http.ResponseWriter, name, mime string) {
	b, err := fs.ReadFile(h.assets, name)
	if err != nil {
		http.Error(w, "asset unavailable", 500)
		return
	}
	w.Header().Set("Content-Type", mime)
	_, _ = w.Write(b)
}

func respond(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(value)
}

func fail(w http.ResponseWriter, status int, message string) {
	respond(w, status, map[string]string{"error": message})
}

func (h *handler) list(w http.ResponseWriter, r *http.Request) {
	files, err := h.files.List(r.Context())
	if err != nil {
		fail(w, 500, "Could not list files")
		return
	}
	respond(w, 200, files)
}

func (h *handler) upload(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, 100<<20)
	if err := r.ParseMultipartForm(8 << 20); err != nil {
		if r.MultipartForm != nil {
			_ = r.MultipartForm.RemoveAll()
		}
		fail(w, 400, "Invalid multipart request or upload exceeds 100 MiB")
		return
	}
	defer r.MultipartForm.RemoveAll()
	headers := r.MultipartForm.File["files"]
	if len(headers) == 0 || len(headers) > 20 {
		fail(w, 400, "Choose between 1 and 20 files")
		return
	}
	uploads := make([]service.Upload, 0, len(headers))
	for _, header := range headers {
		uploads = append(uploads, service.Upload{Name: header.Filename, Open: func() (io.ReadCloser, error) { return header.Open() }})
	}
	files, err := h.files.Upload(r.Context(), uploads)
	if err != nil {
		fail(w, 500, "Could not upload files")
		return
	}
	respond(w, 201, files)
}

func (h *handler) download(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil || id <= 0 {
		fail(w, 400, "Invalid file ID")
		return
	}
	download, err := h.files.Download(r.Context(), id)
	if errors.Is(err, service.ErrNotFound) {
		fail(w, 404, "File not found")
		return
	}
	if errors.Is(err, service.ErrFileMissing) {
		fail(w, 404, "File not found on disk")
		return
	}
	if err != nil {
		fail(w, 500, "Could not open file")
		return
	}
	defer download.File.Close()
	w.Header().Set("Content-Type", download.MimeType)
	w.Header().Set("Content-Disposition", fmt.Sprintf("attachment; filename=%q; filename*=UTF-8''%s", asciiName(download.Name), urlEncode(download.Name)))
	http.ServeContent(w, r, download.Name, time.Time{}, download.File)
}

func asciiName(name string) string {
	return strings.Map(func(r rune) rune {
		if r < 32 || r > 126 || r == '"' || r == '\\' {
			return '_'
		}
		return r
	}, name)
}

func urlEncode(name string) string {
	var b strings.Builder
	for _, c := range []byte(name) {
		if c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c >= '0' && c <= '9' || strings.ContainsRune("!#$&+-.^_`|~", rune(c)) {
			b.WriteByte(c)
		} else {
			fmt.Fprintf(&b, "%%%02X", c)
		}
	}
	return b.String()
}

func (h *handler) delete(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
	var ids []int64
	dec := json.NewDecoder(r.Body)
	if err := dec.Decode(&ids); err != nil || len(ids) == 0 || len(ids) > 1000 {
		fail(w, 400, "Expected a JSON array of 1 to 1000 IDs")
		return
	}
	var extra any
	if err := dec.Decode(&extra); err != io.EOF {
		fail(w, 400, "Unexpected JSON after ID array")
		return
	}
	respond(w, 200, h.files.Delete(r.Context(), ids))
}
