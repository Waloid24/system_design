package infrastructure_test

import (
	"encoding/csv"
	"os"
	"path/filepath"
	"slices"
	"testing"

	"pos/internal/domain"
	"pos/internal/infrastructure"
)

func TestCSVQuotesStudentNamesAndDoesNotInterpretZeroAsMissing(t *testing.T) {
	book := domain.NewGradebook()
	check(t, book.AddStudent("s01", `Ким, Анна "Аня"`))
	check(t, book.AddStudent("s02", "=1+1"))
	check(t, book.AddCriterion("design", "Проектирование", 10, 3))
	check(t, book.GiveEvaluation("s01", "design", 0))
	rows := (domain.ResultCalculator{}).CalculateAll(book, domain.OfficialResultPolicy{})
	path := filepath.Join(t.TempDir(), "results.csv")

	check(t, (infrastructure.CSVResultExporter{}).Export(path, rows))

	file, err := os.Open(path)
	check(t, err)
	defer file.Close()
	records, err := csv.NewReader(file).ReadAll()
	check(t, err)
	if len(records) != 3 {
		t.Fatalf("want a header and two students, got %q", records)
	}
	if !slices.Equal(records[1], []string{"s01", `Ким, Анна "Аня"`, "final", "0.00", "1", "1"}) {
		t.Errorf("wrong CSV row for a zero score: %q", records[1])
	}
	if !slices.Equal(records[2], []string{"s02", "'=1+1", "incomplete", "", "0", "1"}) {
		t.Errorf("wrong CSV row for an unassessed student: %q", records[2])
	}
}
