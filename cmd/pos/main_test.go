package main

import (
	"bytes"
	"encoding/csv"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

func TestConsoleGradebookAndCSV(t *testing.T) {
	path := filepath.Join(t.TempDir(), "Итоги курса.csv")
	input := strings.Join([]string{
		"1", "s01", "Анна Петрова",
		"1", "s02", "Илья Ким",
		"2",
		"3", "design", "Проектирование", "10", "3",
		"3", "review", "Защита", "20", "2",
		"4",
		"5", "s01", "design", "8",
		"5", "s01", "review", "18",
		"6", "s01",
		"9", "s01",
		"7", "s01", "design", "12",
		"9", "s01",
		"7", "s01", "design", "7",
		"9", "s01",
		"11", path,
		"8", "s01", "review",
		"9", "s01",
		"10", "s01",
		"11", path,
		"0",
	}, "\n")
	var output bytes.Buffer

	if err := run(strings.NewReader(input), &output); err != nil {
		t.Fatal(err)
	}

	assertOutput(t, output.String(), []string{
		"s01 — Анна Петрова",
		"s02 — Илья Ким",
		"design — Проектирование (максимум: 10, вес: 3)",
		"review — Защита (максимум: 20, вес: 2)",
		"design — балл: 8",
		"review — балл: 18",
		"Официальный итог: 84.00% (оценено 2 из 2)",
		"Ошибка: балл вне диапазона критерия",
		"Официальный итог: 84.00% (оценено 2 из 2)",
		"Оценка исправлена.",
		"Официальный итог: 78.00% (оценено 2 из 2)",
		"Итоги экспортированы: " + path,
		"Оценка отменена.",
		"Официальный итог недоступен: оценено 1 из 2.",
		"Прогресс (не итог): 70.00% (оценено 1 из 2)",
		"уже существует; выберите другое имя",
	})

	content, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	records, err := csv.NewReader(bytes.NewReader(content)).ReadAll()
	if err != nil {
		t.Fatal(err)
	}
	want := [][]string{
		{"student_id", "student_name", "status", "final_percent", "evaluated_criteria", "total_criteria"},
		{"s01", "Анна Петрова", "final", "78.00", "2", "2"},
		{"s02", "Илья Ким", "incomplete", "", "0", "2"},
	}
	if !reflect.DeepEqual(records, want) {
		t.Fatalf("exported records = %q, want %q", records, want)
	}
}

func TestConsoleRecoversFromNonNumericScore(t *testing.T) {
	input := "5\ns01\ndesign\nвосемь\n2\n0\n"
	var output bytes.Buffer

	if err := run(strings.NewReader(input), &output); err != nil {
		t.Fatal(err)
	}

	assertOutput(t, output.String(), []string{
		`Ошибка: балл: введите целое число, получено "восемь"`,
		"Студентов пока нет.",
	})
}

func assertOutput(t *testing.T, output string, fragments []string) {
	t.Helper()
	rest := output
	for _, fragment := range fragments {
		_, after, found := strings.Cut(rest, fragment)
		if !found {
			t.Fatalf("expected %q in remaining output:\n%s\n\nFull output:\n%s", fragment, rest, output)
		}
		rest = after
	}
}
