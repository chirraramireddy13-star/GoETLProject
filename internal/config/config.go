package config

import (
	"fmt"
	"path/filepath"
	"strings"

	"github.com/go-ini/ini"
)

type Config struct {
	InputType  string
	InputPath  string
	OutputPath string
}

func Load(path string) (*Config, error) {
	file, err := ini.Load(path)
	if err != nil {
		return nil, fmt.Errorf("load config: %w", err)
	}

	section := file.Section("etl")

	inputType := strings.ToLower(strings.TrimSpace(section.Key("input_type").String()))
	inputPath := strings.TrimSpace(section.Key("input_path").String())
	outputPath := strings.TrimSpace(section.Key("output_path").String())

	if inputPath == "" {
		inputPath = strings.TrimSpace(section.Key("input_csv").String())
	}
	if outputPath == "" {
		outputPath = strings.TrimSpace(section.Key("output_csv").String())
	}
	if inputType == "" {
		inputType = inferInputType(inputPath)
	}

	if inputPath == "" {
		return nil, fmt.Errorf("missing input_path in configuration.ini")
	}
	if outputPath == "" {
		return nil, fmt.Errorf("missing output_path in configuration.ini")
	}
	if inputType == "" {
		return nil, fmt.Errorf("missing input_type in configuration.ini")
	}
	if !isSupportedInputType(inputType) {
		return nil, fmt.Errorf("unsupported input_type %q", inputType)
	}

	cfg := &Config{
		InputType:  inputType,
		InputPath:  inputPath,
		OutputPath: outputPath,
	}

	return cfg, nil
}

func inferInputType(inputPath string) string {
	switch strings.ToLower(filepath.Ext(inputPath)) {
	case ".csv":
		return "csv"
	case ".json":
		return "json"
	case ".zip":
		return "zip"
	default:
		return ""
	}
}

func isSupportedInputType(inputType string) bool {
	switch inputType {
	case "csv", "json", "zip":
		return true
	default:
		return false
	}
}
