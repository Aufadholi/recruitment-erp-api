package storage

import (
	"bytes"
	"context"
	"errors"
	"testing"
)

func TestReadAndValidate(t *testing.T) {
	pdfBytes := []byte("%PDF-1.4\n1 0 obj\n<<>>\nendobj\n")
	pngBytes := []byte{0x89, 0x50, 0x4E, 0x47, 0x0D, 0x0A, 0x1A, 0x0A, 0x00, 0x00, 0x00, 0x0D}
	jpgBytes := []byte{0xFF, 0xD8, 0xFF, 0xE0, 0x00, 0x10, 0x4A, 0x46, 0x49, 0x46}
	oversized := bytes.Repeat([]byte("A"), MaxFileSizeBytes+1)

	tests := []struct {
		name    string
		kind    FileKind
		data    []byte
		wantExt string
		wantErr error
	}{
		{name: "cv valid pdf", kind: FileKindCV, data: pdfBytes, wantExt: ".pdf"},
		{name: "ijazah valid pdf", kind: FileKindIjazahNilai, data: pdfBytes, wantExt: ".pdf"},
		{name: "photo valid png", kind: FileKindFotoProfile, data: pngBytes, wantExt: ".png"},
		{name: "photo valid jpg", kind: FileKindFotoProfile, data: jpgBytes, wantExt: ".jpg"},
		{name: "empty file", kind: FileKindCV, data: nil, wantErr: ErrFileEmpty},
		{name: "oversized file", kind: FileKindCV, data: oversized, wantErr: ErrFileTooLarge},
		{name: "cv wrong mime", kind: FileKindCV, data: pngBytes, wantErr: ErrUnsupportedFileType},
		{name: "ijazah wrong mime", kind: FileKindIjazahNilai, data: jpgBytes, wantErr: ErrUnsupportedFileType},
		{name: "photo wrong mime", kind: FileKindFotoProfile, data: pdfBytes, wantErr: ErrUnsupportedFileType},
		{name: "unknown kind", kind: FileKind("OTHER"), data: pdfBytes, wantErr: ErrUnsupportedFileType},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := ReadAndValidate(bytes.NewReader(tc.data), tc.kind)
			if tc.wantErr != nil {
				if !errors.Is(err, tc.wantErr) {
					t.Fatalf("got err %v, want %v", err, tc.wantErr)
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got.Extension != tc.wantExt {
				t.Errorf("got extension %q, want %q", got.Extension, tc.wantExt)
			}
			if got.SizeBytes != int64(len(tc.data)) {
				t.Errorf("got size %d, want %d", got.SizeBytes, len(tc.data))
			}
		})
	}
}

func TestLocalStorage_CRUDAndPathTraversal(t *testing.T) {
	store, err := NewLocalStorage(t.TempDir())
	if err != nil {
		t.Fatalf("NewLocalStorage: %v", err)
	}

	ctx := context.Background()
	content := []byte("hello-pdf")
	objPath := "cv/applicant-1/file.pdf"

	if err := store.Upload(ctx, objPath, "application/pdf", content); err != nil {
		t.Fatalf("Upload: %v", err)
	}

	got, err := store.Read(ctx, objPath)
	if err != nil {
		t.Fatalf("Read: %v", err)
	}
	if !bytes.Equal(got, content) {
		t.Errorf("got %q, want %q", got, content)
	}

	if err := store.Delete(ctx, objPath); err != nil {
		t.Fatalf("Delete: %v", err)
	}

	if _, err := store.Read(ctx, objPath); !errors.Is(err, ErrFileNotFound) {
		t.Errorf("after delete got err %v, want %v", err, ErrFileNotFound)
	}

	if err := store.Upload(ctx, "../escape.txt", "text/plain", content); !errors.Is(err, ErrInvalidObjectPath) {
		t.Errorf("traversal upload got err %v, want %v", err, ErrInvalidObjectPath)
	}
	if _, err := store.Read(ctx, "../../etc/passwd"); !errors.Is(err, ErrInvalidObjectPath) {
		t.Errorf("traversal read got err %v, want %v", err, ErrInvalidObjectPath)
	}
}
