package storage

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

type LocalStorage struct {
	baseDir string
}

func NewLocalStorage(baseDir string) (*LocalStorage, error) {
	baseDir = strings.TrimSpace(baseDir)
	if baseDir == "" {
		baseDir = "./storage"
	}

	absDir, err := filepath.Abs(baseDir)
	if err != nil {
		return nil, fmt.Errorf("resolve local storage dir: %w", err)
	}

	if err := os.MkdirAll(absDir, 0o750); err != nil {
		return nil, fmt.Errorf("create local storage dir: %w", err)
	}

	return &LocalStorage{baseDir: absDir}, nil
}

func (s *LocalStorage) resolvePath(objectPath string) (string, error) {
	cleaned := strings.TrimLeft(filepath.ToSlash(strings.TrimSpace(objectPath)), "/")
	if cleaned == "" {
		return "", ErrInvalidObjectPath
	}

	target := filepath.Join(s.baseDir, filepath.FromSlash(cleaned))
	rel, err := filepath.Rel(s.baseDir, target)
	if err != nil || rel == ".." || strings.HasPrefix(rel, ".."+string(os.PathSeparator)) {
		return "", ErrInvalidObjectPath
	}

	return target, nil
}

func (s *LocalStorage) Upload(ctx context.Context, objectPath string, _ string, data []byte) error {
	if err := ctx.Err(); err != nil {
		return err
	}

	target, err := s.resolvePath(objectPath)
	if err != nil {
		return err
	}

	if err := os.MkdirAll(filepath.Dir(target), 0o750); err != nil {
		return fmt.Errorf("create object parent dir: %w", err)
	}

	if err := os.WriteFile(target, data, 0o600); err != nil {
		return fmt.Errorf("write local file: %w", err)
	}

	return nil
}

func (s *LocalStorage) Read(ctx context.Context, objectPath string) ([]byte, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	target, err := s.resolvePath(objectPath)
	if err != nil {
		return nil, err
	}

	//nolint:gosec
	data, err := os.ReadFile(target)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return nil, ErrFileNotFound
		}
		return nil, fmt.Errorf("read local file: %w", err)
	}

	return data, nil
}

func (s *LocalStorage) Delete(ctx context.Context, objectPath string) error {
	if err := ctx.Err(); err != nil {
		return err
	}

	target, err := s.resolvePath(objectPath)
	if err != nil {
		return err
	}

	if err := os.Remove(target); err != nil && !errors.Is(err, os.ErrNotExist) {
		return fmt.Errorf("delete local file: %w", err)
	}

	return nil
}
