package etl

import (
	"archive/zip"
	"os"
	"path/filepath"
	"testing"

	"GoETLProject/internal/config"
)

func TestLoadConfigParsesIni(t *testing.T) {
	dir := t.TempDir()
	configPath := filepath.Join(dir, "configuration.ini")
	content := "[etl]\ninput_type = csv\ninput_path = ./data/input.csv\noutput_path = ./data/output.csv\n"
	if err := os.WriteFile(configPath, []byte(content), 0o644); err != nil {
		t.Fatalf("write config: %v", err)
	}

	cfg, err := config.Load(configPath)
	if err != nil {
		t.Fatalf("Load() returned error: %v", err)
	}

	if cfg.InputType != "csv" {
		t.Fatalf("unexpected input_type: %q", cfg.InputType)
	}
	if cfg.InputPath != "./data/input.csv" {
		t.Fatalf("unexpected input_path: %q", cfg.InputPath)
	}
	if cfg.OutputPath != "./data/output.csv" {
		t.Fatalf("unexpected output_path: %q", cfg.OutputPath)
	}
}

func TestLoadConfigRejectsUnsupportedType(t *testing.T) {
	dir := t.TempDir()
	configPath := filepath.Join(dir, "configuration.ini")
	content := "[etl]\ninput_type = xml\ninput_path = ./data/input.xml\noutput_path = ./data/output.csv\n"
	if err := os.WriteFile(configPath, []byte(content), 0o644); err != nil {
		t.Fatalf("write config: %v", err)
	}

	if _, err := config.Load(configPath); err == nil {
		t.Fatal("expected config.Load() to reject unsupported input type")
	}
}

func TestRunETLReadsCSVAndWritesOutput(t *testing.T) {
	dir := t.TempDir()
	inputPath := filepath.Join(dir, "input.csv")
	outputPath := filepath.Join(dir, "output.csv")
	configPath := filepath.Join(dir, "configuration.ini")

	inputContent := "name,age\nAlice,30\nBob,25\n"
	if err := os.WriteFile(inputPath, []byte(inputContent), 0o644); err != nil {
		t.Fatalf("write input CSV: %v", err)
	}

	configContent := "[etl]\ninput_type = csv\ninput_path = " + inputPath + "\noutput_path = " + outputPath + "\n"
	if err := os.WriteFile(configPath, []byte(configContent), 0o644); err != nil {
		t.Fatalf("write config: %v", err)
	}

	cfg, err := config.Load(configPath)
	if err != nil {
		t.Fatalf("Load() error: %v", err)
	}

	if err := Run(cfg); err != nil {
		t.Fatalf("Run() error: %v", err)
	}

	output, err := os.ReadFile(outputPath)
	if err != nil {
		t.Fatalf("read output CSV: %v", err)
	}

	if got := string(output); got != "name,age\nALICE,30\nBOB,25\n" {
		t.Fatalf("unexpected output CSV: %q", got)
	}
}

func TestRunETLReadsJSONAndWritesOutput(t *testing.T) {
	dir := t.TempDir()
	inputPath := filepath.Join(dir, "input.json")
	outputPath := filepath.Join(dir, "output.csv")
	configPath := filepath.Join(dir, "configuration.ini")

	inputContent := `[
		{"name":"Alice","age":30},
		{"name":"Bob","age":25}
	]`
	if err := os.WriteFile(inputPath, []byte(inputContent), 0o644); err != nil {
		t.Fatalf("write input JSON: %v", err)
	}

	configContent := "[etl]\ninput_type = json\ninput_path = " + inputPath + "\noutput_path = " + outputPath + "\n"
	if err := os.WriteFile(configPath, []byte(configContent), 0o644); err != nil {
		t.Fatalf("write config: %v", err)
	}

	cfg, err := config.Load(configPath)
	if err != nil {
		t.Fatalf("Load() error: %v", err)
	}

	if err := Run(cfg); err != nil {
		t.Fatalf("Run() error: %v", err)
	}

	output, err := os.ReadFile(outputPath)
	if err != nil {
		t.Fatalf("read output CSV: %v", err)
	}

	if got := string(output); got != "name,age\nALICE,30\nBOB,25\n" {
		t.Fatalf("unexpected output CSV: %q", got)
	}
}

func TestRunETLReadsZIPAndWritesOutput(t *testing.T) {
	dir := t.TempDir()
	zipPath := filepath.Join(dir, "input.zip")
	outputPath := filepath.Join(dir, "output.csv")
	configPath := filepath.Join(dir, "configuration.ini")

	zipFile, err := os.Create(zipPath)
	if err != nil {
		t.Fatalf("create zip: %v", err)
	}
	defer zipFile.Close()

	zipWriter := zip.NewWriter(zipFile)
	fileWriter, err := zipWriter.Create("input.csv")
	if err != nil {
		t.Fatalf("create zip entry: %v", err)
	}
	if _, err := fileWriter.Write([]byte("name,age\nAlice,30\nBob,25\n")); err != nil {
		t.Fatalf("write zip entry: %v", err)
	}
	if err := zipWriter.Close(); err != nil {
		t.Fatalf("close zip writer: %v", err)
	}

	configContent := "[etl]\ninput_type = zip\ninput_path = " + zipPath + "\noutput_path = " + outputPath + "\n"
	if err := os.WriteFile(configPath, []byte(configContent), 0o644); err != nil {
		t.Fatalf("write config: %v", err)
	}

	cfg, err := config.Load(configPath)
	if err != nil {
		t.Fatalf("Load() error: %v", err)
	}

	if err := Run(cfg); err != nil {
		t.Fatalf("Run() error: %v", err)
	}

	output, err := os.ReadFile(outputPath)
	if err != nil {
		t.Fatalf("read output CSV: %v", err)
	}

	if got := string(output); got != "name,age\nALICE,30\nBOB,25\n" {
		t.Fatalf("unexpected output CSV: %q", got)
	}
}

func TestRunETLReadsMultipleFilesInZIPAndWritesOutput(t *testing.T) {
	dir := t.TempDir()
	zipPath := filepath.Join(dir, "input.zip")
	outputPath := filepath.Join(dir, "output.csv")
	configPath := filepath.Join(dir, "configuration.ini")

	zipFile, err := os.Create(zipPath)
	if err != nil {
		t.Fatalf("create zip: %v", err)
	}
	defer zipFile.Close()

	zipWriter := zip.NewWriter(zipFile)
	first, err := zipWriter.Create("part1.csv")
	if err != nil {
		t.Fatalf("create zip entry one: %v", err)
	}
	if _, err := first.Write([]byte("name,age\nAlice,30\n")); err != nil {
		t.Fatalf("write zip entry one: %v", err)
	}
	second, err := zipWriter.Create("part2.csv")
	if err != nil {
		t.Fatalf("create zip entry two: %v", err)
	}
	if _, err := second.Write([]byte("name,age\nBob,25\n")); err != nil {
		t.Fatalf("write zip entry two: %v", err)
	}
	if err := zipWriter.Close(); err != nil {
		t.Fatalf("close zip writer: %v", err)
	}

	configContent := "[etl]\ninput_type = zip\ninput_path = " + zipPath + "\noutput_path = " + outputPath + "\n"
	if err := os.WriteFile(configPath, []byte(configContent), 0o644); err != nil {
		t.Fatalf("write config: %v", err)
	}

	cfg, err := config.Load(configPath)
	if err != nil {
		t.Fatalf("Load() error: %v", err)
	}

	if err := Run(cfg); err != nil {
		t.Fatalf("Run() error: %v", err)
	}

	output, err := os.ReadFile(outputPath)
	if err != nil {
		t.Fatalf("read output CSV: %v", err)
	}

	if got := string(output); got != "name,age\nALICE,30\nBOB,25\n" {
		t.Fatalf("unexpected output CSV: %q", got)
	}
}
