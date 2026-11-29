package infrastructure

import (
	"encoding/csv"
	"errors"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"

	"pos/internal/domain"
)

type CSVResultExporter struct{}

func (CSVResultExporter) Export(path string, rows []domain.StudentResult) error {
	file, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600)
	if errors.Is(err, os.ErrExist) {
		return fmt.Errorf("файл %q уже существует; выберите другое имя", path)
	}
	if err != nil {
		return fmt.Errorf("не удалось создать CSV: %w", err)
	}
	if err := errors.Join(writeResults(file, rows), file.Close()); err != nil {
		return fmt.Errorf("не удалось записать CSV %q: %w", path, err)
	}
	return nil
}

func writeResults(output io.Writer, rows []domain.StudentResult) error {
	writer := csv.NewWriter(output)
	if err := writer.Write([]string{"student_id", "student_name", "status", "final_percent", "evaluated_criteria", "total_criteria"}); err != nil {
		return err
	}
	for _, row := range rows {
		percent := ""
		if row.Result.Status() == domain.Final {
			value, _ := row.Result.Percentage()
			percent = strconv.FormatFloat(value, 'f', 2, 64)
		}
		assessed, total := row.Result.Coverage()
		if err := writer.Write([]string{
			spreadsheetText(string(row.Student.ID())),
			spreadsheetText(row.Student.Name()),
			string(row.Result.Status()),
			percent,
			strconv.Itoa(assessed),
			strconv.Itoa(total),
		}); err != nil {
			return err
		}
	}
	writer.Flush()
	return writer.Error()
}

func spreadsheetText(value string) string {
	text := strings.TrimSpace(value)
	if text != "" && strings.ContainsRune("=+-@", rune(text[0])) {
		return "'" + value
	}
	return value
}
