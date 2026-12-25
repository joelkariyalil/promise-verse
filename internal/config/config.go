package config

import (
	"context"
	"embed"
	"io/fs"
	"log/slog"

	"github.com/joelkariyalil/promise-verse/internal/model"
	"go.yaml.in/yaml/v3"
)

//go:embed verses/*
var VersesConfigFS embed.FS

type VersesConfig struct {
	Promise []model.Verse `yaml:"promise"`
	Command []model.Verse `yaml:"command"`
}

func loadVersesConfig(ctx context.Context, filesystem fs.FS, filePath string) ([]model.Verse, error) {
	versesData, err := fs.ReadFile(filesystem, filePath)
	if err != nil {
		slog.ErrorContext(ctx, "Failed to read verse config file", "error", err)
		return nil, err
	}

	var verses []model.Verse
	if err := yaml.Unmarshal(versesData, &verses); err != nil {
		slog.ErrorContext(ctx, "Failed to unmarshal verse config data", "error", err)
		return nil, err
	}

	return verses, nil
}

func InitVersesConfig(ctx context.Context, filesystem fs.FS, commandVerseFilePath string, promiseVerseFilePath string) (*VersesConfig, error) {
	commandVerses, err := loadVersesConfig(ctx, filesystem, commandVerseFilePath)
	if err != nil {
		slog.ErrorContext(ctx, "Failed to initialize command verses", "error", err)
		return nil, err
	}

	promiseVerses, err := loadVersesConfig(ctx, filesystem, promiseVerseFilePath)
	if err != nil {
		slog.ErrorContext(ctx, "Failed to initialize promise verses", "error", err)
		return nil, err
	}

	return &VersesConfig{
		Promise: promiseVerses,
		Command: commandVerses,
	}, nil
}
