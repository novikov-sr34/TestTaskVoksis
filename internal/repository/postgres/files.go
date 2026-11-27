package postgres

import (
	"context"
	"database/sql"
	"fss/internal/model"
)

type Files struct{ db *sql.DB }

func New(db *sql.DB) *Files { return &Files{db: db} }

func (r *Files) List(ctx context.Context) ([]model.File, error) {
	rows, err := r.db.QueryContext(ctx, "SELECT id, original_file_name, file_size, mime_type, upload_date FROM file_metadata ORDER BY upload_date DESC, id DESC")
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	files := make([]model.File, 0)
	for rows.Next() {
		var f model.File
		if err := rows.Scan(&f.ID, &f.FileName, &f.FileSize, &f.MimeType, &f.UploadDate); err != nil {
			return nil, err
		}
		files = append(files, f)
	}
	return files, rows.Err()
}

func (r *Files) CreateBatch(ctx context.Context, files []model.File) error {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	for i := range files {
		f := &files[i]
		err = tx.QueryRowContext(ctx, "INSERT INTO file_metadata (original_file_name, stored_file_name, file_size, mime_type) VALUES ($1,$2,$3,$4) RETURNING id, upload_date", f.FileName, f.StoredName, f.FileSize, f.MimeType).Scan(&f.ID, &f.UploadDate)
		if err != nil {
			return err
		}
	}
	return tx.Commit()
}

func (r *Files) Find(ctx context.Context, id int64) (model.File, error) {
	var f model.File
	err := r.db.QueryRowContext(ctx, "SELECT original_file_name, stored_file_name, mime_type FROM file_metadata WHERE id=$1", id).Scan(&f.FileName, &f.StoredName, &f.MimeType)
	if err == sql.ErrNoRows {
		return f, model.ErrNotFound
	}
	return f, err
}

func (r *Files) Delete(ctx context.Context, id int64) error {
	_, err := r.db.ExecContext(ctx, "DELETE FROM file_metadata WHERE id=$1", id)
	return err
}
