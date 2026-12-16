package analysis

import (
	"bytes"
	"context"
	"encoding/csv"
	"errors"
	"io"
	"strings"
	"unicode/utf8"
)

const (
	MaxBytes       = 10 * 1024 * 1024
	maxRecordBytes = 128 * 1024
	maxRows        = 100_000
	maxCols        = 128
	maxCells       = 1_000_000
)

type InputError string

func (e InputError) Error() string { return string(e) }

type Delimiter string

const (
	Auto      Delimiter = "auto"
	Comma     Delimiter = "comma"
	Semicolon Delimiter = "semicolon"
	Tab       Delimiter = "tab"
)

func (d Delimiter) Valid() bool {
	switch d {
	case "", Auto, Comma, Semicolon, Tab:
		return true
	default:
		return false
	}
}

func (d Delimiter) reader(data []byte) *csv.Reader {
	reader := csv.NewReader(bytes.NewReader(data))
	reader.FieldsPerRecord = -1
	switch d {
	case Semicolon:
		reader.Comma = ';'
	case Tab:
		reader.Comma = '\t'
	}
	return reader
}

// detectDelimiter samples logical records so delimiters embedded in quoted fields
// and inconsistent candidates do not skew detection.
func detectDelimiter(data []byte) Delimiter {
	fallback, fallbackWidth := Comma, 0
	best, bestWidth := Comma, 0
	for _, delimiter := range []Delimiter{Comma, Semicolon, Tab} {
		reader := delimiter.reader(data)
		header, err := reader.Read()
		if err != nil {
			continue
		}
		width := len(header)
		if width > fallbackWidth {
			fallback, fallbackWidth = delimiter, width
		}
		if width > bestWidth && width > 1 && consistentSample(reader, width) {
			best, bestWidth = delimiter, width
		}
	}
	if bestWidth > 0 {
		return best
	}
	// Prefer a useful row-width error to silently treating a ragged CSV as one column.
	return fallback
}

func consistentSample(reader *csv.Reader, width int) bool {
	matched := 0
	for range 24 {
		row, err := reader.Read()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return false
		}
		if trimRecord(row) {
			if len(row) != width {
				return false
			}
			matched++
		}
	}
	return matched > 0
}

type Dataset struct {
	Headers   []string   `json:"headers"`
	Rows      [][]string `json:"rows"`
	Delimiter Delimiter  `json:"-"`
}

func Parse(ctx context.Context, data []byte) (Dataset, error) {
	return ParseWithDelimiter(ctx, data, Auto)
}

func ParseWithDelimiter(ctx context.Context, data []byte, delimiter Delimiter) (Dataset, error) {
	if !delimiter.Valid() {
		return Dataset{}, InputError("Выберите допустимый разделитель CSV.")
	}
	data = bytes.TrimPrefix(data, []byte{0xef, 0xbb, 0xbf})
	if !utf8.Valid(data) || bytes.IndexByte(data, 0) >= 0 {
		return Dataset{}, InputError("Загрузите текстовый CSV в кодировке UTF-8.")
	}
	if err := prepareRecords(ctx, data); err != nil {
		return Dataset{}, err
	}
	if delimiter == "" || delimiter == Auto {
		delimiter = detectDelimiter(data)
	}
	reader := delimiter.reader(data)
	headers, err := reader.Read()
	if err != nil {
		return Dataset{}, InputError("Нужны корректные заголовки CSV.")
	}
	if len(headers) > maxCols {
		return Dataset{}, InputError("В CSV может быть не более 128 столбцов.")
	}
	seen := make(map[string]bool, len(headers))
	for i, field := range headers {
		name := strings.TrimSpace(field)
		if name == "" || seen[name] {
			return Dataset{}, InputError("Названия столбцов должны быть заполнены и уникальны.")
		}
		headers[i] = name
		seen[name] = true
	}

	rows := make([][]string, 0)
	for {
		if len(rows)%512 == 0 {
			if err := ctx.Err(); err != nil {
				return Dataset{}, err
			}
		}
		record, err := reader.Read()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return Dataset{}, InputError("Проверьте кавычки и формат строк CSV.")
		}
		if !trimRecord(record) {
			continue
		}
		if len(record) != len(headers) {
			return Dataset{}, InputError("Количество полей в строках не совпадает с заголовком.")
		}
		if len(rows) == maxRows || (len(rows)+1)*len(headers) > maxCells {
			return Dataset{}, InputError("CSV превышает лимит в 100 000 строк или 1 000 000 ячеек.")
		}
		rows = append(rows, record)
	}
	if len(rows) == 0 {
		return Dataset{}, InputError("Нужны заголовки и хотя бы одна строка данных.")
	}
	return Dataset{Headers: headers, Rows: rows, Delimiter: delimiter}, nil
}

func trimRecord(record []string) bool {
	hasValue := false
	for i, value := range record {
		record[i] = strings.TrimSpace(value)
		hasValue = hasValue || record[i] != ""
	}
	return hasValue
}

// prepareRecords accepts legacy CR line endings and limits allocation by encoding/csv.
func prepareRecords(ctx context.Context, data []byte) error {
	quoted := false
	start := 0
	for i, value := range data {
		if i%16384 == 0 {
			if err := ctx.Err(); err != nil {
				return err
			}
		}
		if i-start >= maxRecordBytes {
			return InputError("Одна из записей CSV превышает 128 КиБ.")
		}
		switch value {
		case '"':
			quoted = !quoted
		case '\n':
			if !quoted {
				start = i + 1
			}
		case '\r':
			if !quoted && (i+1 == len(data) || data[i+1] != '\n') {
				data[i] = '\n'
				start = i + 1
			}
		}
	}
	return nil
}
