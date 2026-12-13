package documents

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"net/http"
	"path/filepath"
	"regexp"
	"strings"

	"go.laravel.com/config"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/storage"
	"go.laravel.com/web"

	"app/modules/documents/models"
	"app/modules/platform"
)

const (
	// PermissionFilesView guards reading stored files.
	PermissionFilesView = "documents.files.view"
	// PermissionFilesManage guards storing and deleting files.
	PermissionFilesManage = "documents.files.manage"
	// MaxFileSize is the largest file the first slice accepts.
	MaxFileSize = 10 << 20
)

var (
	mimePattern     = regexp.MustCompile(`^[a-z0-9][a-z0-9!#$&^_.+-]*/[a-z0-9][a-z0-9!#$&^_.+-]*$`)
	categoryPattern = regexp.MustCompile(`^[a-z][a-z0-9_]*$`)
)

// FileInput describes a file to store.
type FileInput struct {
	OriginalName string
	MimeType     string
	Category     string
	UploadedBy   *int64
	Content      []byte
}

// StoreFile writes content to the school's storage namespace and records its
// metadata. If the row cannot be saved, the stored object is removed.
func StoreFile(ctx context.Context, in FileInput) (*models.File, error) {
	schoolID, err := platform.SchoolID(ctx)
	if err != nil {
		return nil, err
	}

	name := strings.TrimSpace(in.OriginalName)
	if name == "" || len(name) > 255 {
		return nil, web.Errorf(http.StatusUnprocessableEntity, "Nama file wajib diisi maksimal 255 karakter.")
	}

	mimeType := strings.ToLower(strings.TrimSpace(in.MimeType))
	if len(mimeType) > 100 || !mimePattern.MatchString(mimeType) {
		return nil, web.Errorf(http.StatusUnprocessableEntity, "Tipe MIME tidak valid.")
	}

	category := strings.TrimSpace(in.Category)
	if category != "" && (len(category) > 60 || !categoryPattern.MatchString(category)) {
		return nil, web.Errorf(http.StatusUnprocessableEntity, "Kategori tidak valid.")
	}

	if len(in.Content) == 0 {
		return nil, web.Errorf(http.StatusUnprocessableEntity, "File kosong.")
	}
	if len(in.Content) > MaxFileSize {
		return nil, web.Errorf(http.StatusUnprocessableEntity, "File maksimal 10 MB.")
	}

	extension := strings.ToLower(filepath.Ext(name))
	if len(extension) > 10 {
		extension = ""
	}
	suffix, err := randomName()
	if err != nil {
		return nil, err
	}

	path, err := platform.StoragePath(ctx, "files", suffix+extension)
	if err != nil {
		return nil, err
	}

	if err := storage.Put(ctx, path, in.Content); err != nil {
		return nil, err
	}

	var categoryPtr *string
	if category != "" {
		categoryPtr = &category
	}
	sum := sha256.Sum256(in.Content)

	file := &models.File{
		SchoolID:     schoolID,
		UploadedBy:   in.UploadedBy,
		Disk:         config.From(ctx).Filesystems.Default,
		Path:         path,
		OriginalName: name,
		MimeType:     mimeType,
		SizeBytes:    int64(len(in.Content)),
		Checksum:     hex.EncodeToString(sum[:]),
		Category:     categoryPtr,
	}
	if err := model.Create(ctx, file); err != nil {
		_ = storage.Delete(ctx, path)

		return nil, err
	}

	return file, nil
}

// File returns the file metadata when it belongs to the school in ctx.
func File(ctx context.Context, fileID int64) (*models.File, error) {
	schoolID, err := platform.SchoolID(ctx)
	if err != nil {
		return nil, err
	}

	file, err := model.Query[models.File]().
		WhereEq("id", fileID).
		WhereEq("school_id", schoolID).
		First(ctx)
	if err != nil {
		if db.IsNotFound(err) {
			return nil, web.Errorf(http.StatusNotFound, "File tidak ditemukan.")
		}

		return nil, err
	}

	return &file, nil
}

// FileContent reads the bytes of a file that belongs to the school in ctx.
func FileContent(ctx context.Context, fileID int64) ([]byte, error) {
	file, err := File(ctx, fileID)
	if err != nil {
		return nil, err
	}

	return storage.GetWithLimit(ctx, file.Path, MaxFileSize)
}

// DeleteFile removes a file's object and metadata.
func DeleteFile(ctx context.Context, fileID int64) error {
	file, err := File(ctx, fileID)
	if err != nil {
		return err
	}

	if err := storage.Delete(ctx, file.Path); err != nil {
		return err
	}

	return model.Delete(ctx, file)
}

func randomName() (string, error) {
	buf := make([]byte, 16)
	if _, err := rand.Read(buf); err != nil {
		return "", err
	}

	return hex.EncodeToString(buf), nil
}
