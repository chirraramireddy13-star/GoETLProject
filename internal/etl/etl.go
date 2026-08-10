package etl

import (
	"archive/zip"
	"encoding/csv"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"GoETLProject/internal/config"
)

func Run(cfg *config.Config) error {
	if cfg == nil {
		return fmt.Errorf("config is required")
	}

	records, err := readRecords(cfg.InputType, cfg.InputPath)
	if err != nil {
		return fmt.Errorf("read source records: %w", err)
	}
	if len(records) == 0 {
		return fmt.Errorf("input source is empty")
	}

	if err := os.MkdirAll(filepath.Dir(cfg.OutputPath), 0o755); err != nil {
		return fmt.Errorf("create output directory: %w", err)
	}

	outputFile, err := os.Create(cfg.OutputPath)
	if err != nil {
		return fmt.Errorf("create output CSV: %w", err)
	}
	defer outputFile.Close()

	writer := csv.NewWriter(outputFile)
	defer writer.Flush()

	for i, record := range records {
		if i == 0 {
			if err := writer.Write(record); err != nil {
				return fmt.Errorf("write output header: %w", err)
			}
			continue
		}

		upperRecord := make([]string, len(record))
		for j, value := range record {
			upperRecord[j] = strings.ToUpper(value)
		}
		if err := writer.Write(upperRecord); err != nil {
			return fmt.Errorf("write output row: %w", err)
		}
	}

	writer.Flush()
	if err := writer.Error(); err != nil {
		return fmt.Errorf("write output CSV: %w", err)
	}

	return nil
}

func readRecords(inputType, inputPath string) ([][]string, error) {
	switch strings.ToLower(inputType) {
	case "csv":
		return readCSVRecords(inputPath)
	case "json":
		return readJSONRecords(inputPath)
	case "zip":
		return readZIPRecords(inputPath)
	default:
		return nil, fmt.Errorf("unsupported input type %q", inputType)
	}
}

func readCSVRecords(path string) ([][]string, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("open input CSV: %w", err)
	}
	defer file.Close()

	reader := csv.NewReader(file)
	records, err := reader.ReadAll()
	if err != nil {
		return nil, fmt.Errorf("read CSV records: %w", err)
	}
	if len(records) == 0 {
		return nil, fmt.Errorf("input CSV is empty")
	}

	return records, nil
}

func readJSONRecords(path string) ([][]string, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read JSON input: %w", err)
	}

	fieldOrder, err := orderedJSONFields(data)
	if err != nil {
		return nil, err
	}

	var records []map[string]any
	if err := json.Unmarshal(data, &records); err != nil {
		return nil, fmt.Errorf("unmarshal JSON records: %w", err)
	}
	if len(records) == 0 {
		return nil, fmt.Errorf("input JSON is empty")
	}

	outputRows := make([][]string, 0, len(records)+1)
	outputRows = append(outputRows, fieldOrder)
	for _, record := range records {
		row := make([]string, len(fieldOrder))
		for i, field := range fieldOrder {
			row[i] = fmt.Sprint(record[field])
		}
		outputRows = append(outputRows, row)
	}

	return outputRows, nil
}

func readZIPRecords(path string) ([][]string, error) {
	archive, err := zip.OpenReader(path)
	if err != nil {
		return nil, fmt.Errorf("open zip file: %w", err)
	}
	defer archive.Close()

	outputRows := make([][]string, 0)
	for _, file := range archive.File {
		if file.FileInfo().IsDir() {
			continue
		}

		reader, err := file.Open()
		if err != nil {
			return nil, fmt.Errorf("open zip member %q: %w", file.Name, err)
		}

		content, err := io.ReadAll(reader)
		reader.Close()
		if err != nil {
			return nil, fmt.Errorf("read zip member %q: %w", file.Name, err)
		}

		switch strings.ToLower(filepath.Ext(file.Name)) {
		case ".csv":
			rows, err := readCSVRecordsFromBytes(content)
			if err != nil {
				return nil, err
			}
			outputRows = append(outputRows, rows...)
		case ".json":
			rows, err := readJSONRecordsFromBytes(content)
			if err != nil {
				return nil, err
			}
			outputRows = append(outputRows, rows...)
		}
	}

	if len(outputRows) == 0 {
		return nil, fmt.Errorf("no csv or json files found inside zip archive")
	}

	return normalizeRecords(outputRows), nil
}

func readCSVRecordsFromBytes(content []byte) ([][]string, error) {
	reader := csv.NewReader(strings.NewReader(string(content)))
	records, err := reader.ReadAll()
	if err != nil {
		return nil, fmt.Errorf("read CSV records from zip: %w", err)
	}
	if len(records) == 0 {
		return nil, fmt.Errorf("input CSV inside zip is empty")
	}
	return records, nil
}

func readJSONRecordsFromBytes(content []byte) ([][]string, error) {
	fieldOrder, err := orderedJSONFields(content)
	if err != nil {
		return nil, err
	}

	var records []map[string]any
	if err := json.Unmarshal(content, &records); err != nil {
		return nil, fmt.Errorf("unmarshal JSON records from zip: %w", err)
	}
	if len(records) == 0 {
		return nil, fmt.Errorf("input JSON inside zip is empty")
	}

	outputRows := make([][]string, 0, len(records)+1)
	outputRows = append(outputRows, fieldOrder)
	for _, record := range records {
		row := make([]string, len(fieldOrder))
		for i, field := range fieldOrder {
			row[i] = fmt.Sprint(record[field])
		}
		outputRows = append(outputRows, row)
	}

	return outputRows, nil
}

func orderedJSONFields(data []byte) ([]string, error) {
	var keyPattern = regexp.MustCompile(`"([^"]+)"\s*:`)
	matches := keyPattern.FindAllStringSubmatch(string(data), -1)
	if len(matches) == 0 {
		return nil, fmt.Errorf("could not detect JSON fields")
	}

	seen := make(map[string]struct{})
	fields := make([]string, 0, len(matches))
	for _, match := range matches {
		key := match[1]
		if _, ok := seen[key]; ok {
			continue
		}
		seen[key] = struct{}{}
		fields = append(fields, key)
	}

	return fields, nil
}

func normalizeRecords(rows [][]string) [][]string {
	if len(rows) == 0 {
		return nil
	}

	header := rows[0]
	result := [][]string{header}
	for _, row := range rows[1:] {
		if len(row) != len(header) {
			continue
		}
		if equalStrings(row, header) {
			continue
		}
		result = append(result, row)
	}
	return result
}

func equalStrings(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}
