package sqlstream

import (
	"encoding/base64"
	"encoding/csv"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"strings"
	"time"
	"unicode/utf8"
)

type BatchReader interface {
	NextBatch(batchSize int) (rows [][]any, done bool, err error)
}

var ErrNoResultColumns = errors.New("query returned no result columns")

type ExportFormat uint8

const (
	CSV ExportFormat = iota
	JSON
	Markdown
	SQLInsert
)

// SliceReader streams an in-memory slice of rows through the standard BatchReader interface.
type SliceReader struct {
	Rows [][]any
	pos  int
}

func (reader *SliceReader) NextBatch(batchSize int) ([][]any, bool, error) {
	if batchSize <= 0 {
		batchSize = DefaultBatchSize
	}
	if reader.pos >= len(reader.Rows) {
		return nil, true, nil
	}
	end := reader.pos + batchSize
	if end > len(reader.Rows) {
		end = len(reader.Rows)
	}
	batch := reader.Rows[reader.pos:end]
	reader.pos = end
	return batch, reader.pos >= len(reader.Rows), nil
}

func WriteCSV(output io.Writer, columns []Column, source BatchReader) (int64, error) {
	if len(columns) == 0 {
		return 0, ErrNoResultColumns
	}
	writer := csv.NewWriter(output)
	header := make([]string, len(columns))
	for i, column := range columns {
		header[i] = column.Name
	}
	if err := writer.Write(header); err != nil {
		return 0, err
	}

	var total int64
	for {
		rows, done, err := source.NextBatch(DefaultBatchSize)
		if err != nil {
			return total, err
		}
		for _, row := range rows {
			record := make([]string, len(columns))
			for i := range record {
				if i < len(row) {
					record[i] = exportText(row[i], columns[i].DatabaseType)
				}
			}
			if err := writer.Write(record); err != nil {
				return total, err
			}
			total++
		}
		writer.Flush()
		if err := writer.Error(); err != nil {
			return total, err
		}
		if done {
			return total, nil
		}
	}
}

// WriteJSON streams an object containing column names and a rows array. Text
// columns returned as byte slices are decoded as UTF-8; other byte slices use
// encoding/json's base64 representation to preserve binary values.
func WriteJSON(output io.Writer, columns []Column, source BatchReader) (int64, error) {
	if len(columns) == 0 {
		return 0, ErrNoResultColumns
	}
	encoder := json.NewEncoder(output)
	if _, err := io.WriteString(output, `{"columns":`); err != nil {
		return 0, err
	}
	names := make([]string, len(columns))
	for i, column := range columns {
		names[i] = column.Name
	}
	if err := encoder.Encode(names); err != nil {
		return 0, err
	}
	if _, err := io.WriteString(output, `,"rows":[`); err != nil {
		return 0, err
	}

	var total int64
	first := true
	for {
		rows, done, err := source.NextBatch(DefaultBatchSize)
		if err != nil {
			return total, err
		}
		for _, row := range rows {
			if !first {
				if _, err := io.WriteString(output, ","); err != nil {
					return total, err
				}
			}
			first = false
			encodedRow := make([]any, len(columns))
			for i := range encodedRow {
				if i < len(row) {
					encodedRow[i] = exportJSONValue(row[i], columns[i].DatabaseType)
				}
			}
			if err := encoder.Encode(encodedRow); err != nil {
				return total, err
			}
			total++
		}
		if done {
			if _, err := io.WriteString(output, "]}"); err != nil {
				return total, err
			}
			return total, nil
		}
	}
}

func exportJSONValue(value any, databaseType string) any {
	data, ok := value.([]byte)
	if !ok {
		return value
	}
	typ := strings.ToUpper(databaseType)
	if (typ == "JSON" || typ == "JSONB") && json.Valid(data) {
		return json.RawMessage(data)
	}
	textColumn := strings.Contains(typ, "TEXT") || strings.Contains(typ, "CHAR") || strings.Contains(typ, "CLOB")
	if textColumn && utf8.Valid(data) {
		return string(data)
	}
	return data
}

func exportText(value any, databaseType string) string {
	switch value := value.(type) {
	case nil:
		return ""
	case []byte:
		typ := strings.ToUpper(databaseType)
		if typ == "" || strings.Contains(typ, "BLOB") || strings.Contains(typ, "BINARY") || strings.Contains(typ, "BYTEA") || !utf8.Valid(value) {
			return "base64:" + base64.StdEncoding.EncodeToString(value)
		}
		return strings.ToValidUTF8(string(value), "�")
	case time.Time:
		return value.Format(time.RFC3339Nano)
	default:
		return fmt.Sprint(value)
	}
}

// WriteMarkdown streams rows as a GitHub-flavored Markdown table.
func WriteMarkdown(output io.Writer, columns []Column, source BatchReader) (int64, error) {
	if len(columns) == 0 {
		return 0, ErrNoResultColumns
	}
	writeRow := func(cells []string) error {
		var b strings.Builder
		b.WriteByte('|')
		for _, cell := range cells {
			b.WriteByte(' ')
			b.WriteString(escapeMarkdownCell(cell))
			b.WriteString(" |")
		}
		b.WriteByte('\n')
		_, err := io.WriteString(output, b.String())
		return err
	}
	header := make([]string, len(columns))
	sep := make([]string, len(columns))
	for i, column := range columns {
		header[i] = column.Name
		sep[i] = "---"
	}
	if err := writeRow(header); err != nil {
		return 0, err
	}
	if err := writeRow(sep); err != nil {
		return 0, err
	}
	var total int64
	for {
		rows, done, err := source.NextBatch(DefaultBatchSize)
		if err != nil {
			return total, err
		}
		for _, row := range rows {
			record := make([]string, len(columns))
			for i := range record {
				if i < len(row) {
					if row[i] == nil {
						record[i] = "NULL"
					} else {
						record[i] = exportText(row[i], columns[i].DatabaseType)
					}
				}
			}
			if err := writeRow(record); err != nil {
				return total, err
			}
			total++
		}
		if done {
			return total, nil
		}
	}
}

func escapeMarkdownCell(text string) string {
	text = strings.ReplaceAll(text, "|", `\|`)
	text = strings.ReplaceAll(text, "\r\n", "<br>")
	text = strings.ReplaceAll(text, "\n", "<br>")
	text = strings.ReplaceAll(text, "\r", "<br>")
	return text
}

// WriteSQLInsert streams rows as standard SQL INSERT statements.
func WriteSQLInsert(output io.Writer, tableName string, columns []Column, source BatchReader) (int64, error) {
	if len(columns) == 0 {
		return 0, ErrNoResultColumns
	}
	if strings.TrimSpace(tableName) == "" {
		tableName = "query_results"
	}
	quotedTable := quoteSQLIdentifier(tableName)
	colNames := make([]string, len(columns))
	for i, column := range columns {
		colNames[i] = quoteSQLIdentifier(column.Name)
	}
	prefix := fmt.Sprintf("INSERT INTO %s (%s) VALUES (", quotedTable, strings.Join(colNames, ", "))

	var total int64
	for {
		rows, done, err := source.NextBatch(DefaultBatchSize)
		if err != nil {
			return total, err
		}
		for _, row := range rows {
			vals := make([]string, len(columns))
			for i := range vals {
				var value any
				if i < len(row) {
					value = row[i]
				}
				vals[i] = formatSQLInsertLiteral(value, columns[i].DatabaseType)
			}
			if _, err := io.WriteString(output, prefix+strings.Join(vals, ", ")+");\n"); err != nil {
				return total, err
			}
			total++
		}
		if done {
			return total, nil
		}
	}
}

func quoteSQLIdentifier(name string) string {
	return `"` + strings.ReplaceAll(name, `"`, `""`) + `"`
}

func formatSQLInsertLiteral(value any, databaseType string) string {
	switch v := value.(type) {
	case nil:
		return "NULL"
	case bool:
		if v {
			return "TRUE"
		}
		return "FALSE"
	case int, int8, int16, int32, int64, uint, uint8, uint16, uint32, uint64, float32, float64:
		return fmt.Sprint(v)
	case []byte:
		typ := strings.ToUpper(databaseType)
		if (strings.Contains(typ, "TEXT") || strings.Contains(typ, "CHAR") || strings.Contains(typ, "CLOB") || strings.Contains(typ, "JSON")) && utf8.Valid(v) {
			return quoteSQLString(string(v))
		}
		return quoteSQLString("base64:" + base64.StdEncoding.EncodeToString(v))
	case time.Time:
		return quoteSQLString(v.Format(time.RFC3339Nano))
	default:
		return quoteSQLString(fmt.Sprint(v))
	}
}

func quoteSQLString(text string) string {
	return "'" + strings.ReplaceAll(text, "'", "''") + "'"
}

// WriteExport dispatches to the requested ExportFormat writer.
func WriteExport(output io.Writer, format ExportFormat, tableName string, columns []Column, source BatchReader) (int64, error) {
	switch format {
	case CSV:
		return WriteCSV(output, columns, source)
	case JSON:
		return WriteJSON(output, columns, source)
	case Markdown:
		return WriteMarkdown(output, columns, source)
	case SQLInsert:
		return WriteSQLInsert(output, tableName, columns, source)
	default:
		return 0, fmt.Errorf("unsupported export format %d", format)
	}
}
