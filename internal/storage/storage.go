package storage

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
)

const MaxFileSizeBytes = 500 * 1024

type FileKind string

const (
	FileKindCV          FileKind = "CV"
	FileKindFotoProfile FileKind = "FOTO_PROFILE"
	FileKindIjazahNilai FileKind = "IJAZAH/NILAI"
)

var (
	ErrFileTooLarge        = errors.New("ukuran file melebihi batas maksimal 500 KB")
	ErrFileEmpty           = errors.New("file tidak boleh kosong")
	ErrUnsupportedFileType = errors.New("format file tidak didukung")
	ErrFileNotFound        = errors.New("file tidak ditemukan di storage")
	ErrInvalidObjectPath   = errors.New("path file tidak valid")
)

type ValidatedFile struct {
	Data      []byte
	MimeType  string
	Extension string
	SizeBytes int64
}

type Provider interface {
	Upload(ctx context.Context, objectPath string, contentType string, data []byte) error
	Read(ctx context.Context, objectPath string) ([]byte, error)
	Delete(ctx context.Context, objectPath string) error
}

func ReadAndValidate(r io.Reader, kind FileKind) (*ValidatedFile, error) {
	data, err := io.ReadAll(io.LimitReader(r, MaxFileSizeBytes+1))
	if err != nil {
		return nil, fmt.Errorf("read upload stream: %w", err)
	}
	if len(data) == 0 {
		return nil, ErrFileEmpty
	}
	if len(data) > MaxFileSizeBytes {
		return nil, ErrFileTooLarge
	}

	mimeType := http.DetectContentType(data)

	switch kind {
	case FileKindCV:
		if mimeType != "application/pdf" {
			return nil, fmt.Errorf("%w: CV wajib berformat PDF", ErrUnsupportedFileType)
		}
		return &ValidatedFile{
			Data:      data,
			MimeType:  mimeType,
			Extension: ".pdf",
			SizeBytes: int64(len(data)),
		}, nil

	case FileKindIjazahNilai:
		if mimeType != "application/pdf" {
			return nil, fmt.Errorf("%w: ijazah/nilai wajib berformat PDF", ErrUnsupportedFileType)
		}
		return &ValidatedFile{
			Data:      data,
			MimeType:  mimeType,
			Extension: ".pdf",
			SizeBytes: int64(len(data)),
		}, nil

	case FileKindFotoProfile:
		switch mimeType {
		case "image/jpeg":
			return &ValidatedFile{Data: data, MimeType: mimeType, Extension: ".jpg", SizeBytes: int64(len(data))}, nil
		case "image/png":
			return &ValidatedFile{Data: data, MimeType: mimeType, Extension: ".png", SizeBytes: int64(len(data))}, nil
		case "image/webp":
			return &ValidatedFile{Data: data, MimeType: mimeType, Extension: ".webp", SizeBytes: int64(len(data))}, nil
		default:
			return nil, fmt.Errorf("%w: foto profil wajib berformat JPG, PNG, atau WebP", ErrUnsupportedFileType)
		}

	default:
		return nil, fmt.Errorf("%w: jenis file tidak dikenali", ErrUnsupportedFileType)
	}
}
