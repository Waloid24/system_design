package console

import (
	"bufio"
	"fmt"
	"io"
	"strconv"
	"strings"

	"pos/internal/application"
	"pos/internal/domain"
)

const menu = `ПОС — преподавательская оценка студентов
 1  Добавить студента
 2  Список студентов
 3  Добавить критерий
 4  Показать рубрикатор
 5  Выставить оценку
 6  Показать оценки студента
 7  Исправить оценку
 8  Отменить оценку
 9  Рассчитать официальный итог
10  Показать прогресс по проверенным критериям
11  Экспортировать итоги в CSV
 ?  Показать меню
 0  Выйти
`

type Console struct {
	gradebook *application.GradebookService
	results   *application.ResultsFacade
}

func New(gradebook *application.GradebookService, results *application.ResultsFacade) *Console {
	return &Console{gradebook: gradebook, results: results}
}

func (c *Console) Run(input io.Reader, output io.Writer) error {
	s := session{input: bufio.NewScanner(input), output: output}
	s.print("%s", menu)
	for {
		action, err := s.read("\nКоманда (?): ")
		if err == io.EOF && s.err == nil {
			return nil
		}
		if err != nil {
			return err
		}
		if action == "0" {
			return nil
		}
		err = c.execute(&s, action)
		if s.err != nil {
			return s.err
		}
		if err == io.EOF {
			return nil
		}
		if err != nil {
			s.print("Ошибка: %v\n", err)
		}
	}
}

func (c *Console) execute(s *session, action string) error {
	switch action {
	case "":
		return nil
	case "?":
		s.print("%s", menu)
	case "1":
		values, err := s.fields("ID студента: ", "Имя студента: ")
		if err != nil {
			return err
		}
		if err := c.gradebook.AddStudent(domain.StudentID(values[0]), values[1]); err != nil {
			return err
		}
		s.print("Студент добавлен.\n")
	case "2":
		return c.showStudents(s)
	case "3":
		return c.addCriterion(s)
	case "4":
		return c.showCriteria(s)
	case "5", "7", "8":
		return c.changeEvaluation(s, action)
	case "6":
		return c.showEvaluations(s)
	case "9", "10":
		return c.showResult(s, action == "10")
	case "11":
		path, err := s.read("Путь к новому CSV-файлу: ")
		if err != nil {
			return err
		}
		if path == "" {
			return fmt.Errorf("укажите путь к файлу")
		}
		if err := c.results.ExportFinalResults(path); err != nil {
			return err
		}
		s.print("Итоги экспортированы: %s\n", path)
	default:
		return fmt.Errorf("неизвестная команда %q; введите ? для справки", action)
	}
	return nil
}

func (c *Console) addCriterion(s *session) error {
	values, err := s.fields("ID критерия: ", "Название критерия: ", "Максимальный балл: ", "Относительный вес: ")
	if err != nil {
		return err
	}
	maxScore, err := parseInt(values[2], "максимальный балл")
	if err != nil {
		return err
	}
	weight, err := parseInt(values[3], "вес")
	if err != nil {
		return err
	}
	if err := c.gradebook.AddCriterion(domain.CriterionID(values[0]), values[1], maxScore, weight); err != nil {
		return err
	}
	s.print("Критерий добавлен.\n")
	return nil
}

func (c *Console) changeEvaluation(s *session, action string) error {
	values, err := s.fields("ID студента: ", "ID критерия: ")
	if err != nil {
		return err
	}
	student, criterion := domain.StudentID(values[0]), domain.CriterionID(values[1])
	if action == "8" {
		if err := c.gradebook.CancelEvaluation(student, criterion); err != nil {
			return err
		}
		s.print("Оценка отменена.\n")
		return nil
	}
	text, err := s.read("Балл: ")
	if err != nil {
		return err
	}
	points, err := parseInt(text, "балл")
	if err != nil {
		return err
	}
	if action == "7" {
		if err := c.gradebook.CorrectEvaluation(student, criterion, points); err != nil {
			return err
		}
		s.print("Оценка исправлена.\n")
		return nil
	}
	if err := c.gradebook.GiveEvaluation(student, criterion, points); err != nil {
		return err
	}
	s.print("Оценка выставлена.\n")
	return nil
}

func (c *Console) showStudents(s *session) error {
	students, err := c.gradebook.Students()
	if err != nil {
		return err
	}
	if len(students) == 0 {
		s.print("Студентов пока нет.\n")
	}
	for _, student := range students {
		s.print("%s — %s\n", student.ID(), student.Name())
	}
	return nil
}

func (c *Console) showCriteria(s *session) error {
	criteria, err := c.gradebook.Criteria()
	if err != nil {
		return err
	}
	if len(criteria) == 0 {
		s.print("Рубрикатор пуст.\n")
	}
	for _, criterion := range criteria {
		s.print("%s — %s (максимум: %d, вес: %d)\n", criterion.ID(), criterion.Name(), criterion.MaxScore(), criterion.Weight())
	}
	return nil
}

func (c *Console) showEvaluations(s *session) error {
	id, err := s.read("ID студента: ")
	if err != nil {
		return err
	}
	evaluations, err := c.gradebook.EvaluationsFor(domain.StudentID(id))
	if err != nil {
		return err
	}
	if len(evaluations) == 0 {
		s.print("У студента пока нет оценок.\n")
	}
	for _, evaluation := range evaluations {
		s.print("%s — балл: %d\n", evaluation.CriterionID(), evaluation.Score().Points())
	}
	return nil
}

func (c *Console) showResult(s *session, progress bool) error {
	id, err := s.read("ID студента: ")
	if err != nil {
		return err
	}
	calculate, label := c.results.OfficialResult, "Официальный итог"
	if progress {
		calculate, label = c.results.Progress, "Прогресс (не итог)"
	}
	result, err := calculate(domain.StudentID(id))
	if err != nil {
		return err
	}
	assessed, total := result.Coverage()
	if result.Status() == domain.NoCriteria {
		s.print("%s недоступен: рубрикатор пуст.\n", label)
	} else if percent, ok := result.Percentage(); ok {
		s.print("%s: %.2f%% (оценено %d из %d)\n", label, percent, assessed, total)
	} else {
		s.print("%s недоступен: оценено %d из %d.\n", label, assessed, total)
	}
	return nil
}

func parseInt(text, name string) (int, error) {
	value, err := strconv.Atoi(text)
	if err != nil {
		return 0, fmt.Errorf("%s: введите целое число, получено %q", name, text)
	}
	return value, nil
}

type session struct {
	input  *bufio.Scanner
	output io.Writer
	err    error
}

func (s *session) print(format string, values ...any) {
	if s.err == nil {
		_, s.err = fmt.Fprintf(s.output, format, values...)
	}
}

func (s *session) read(prompt string) (string, error) {
	s.print("%s", prompt)
	if s.err != nil {
		return "", s.err
	}
	if s.input.Scan() {
		return strings.TrimSpace(s.input.Text()), nil
	}
	if err := s.input.Err(); err != nil {
		s.err = err
		return "", err
	}
	return "", io.EOF
}

func (s *session) fields(prompts ...string) ([]string, error) {
	values := make([]string, 0, len(prompts))
	for _, prompt := range prompts {
		value, err := s.read(prompt)
		if err != nil {
			return nil, err
		}
		values = append(values, value)
	}
	return values, nil
}
