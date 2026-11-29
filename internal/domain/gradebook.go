package domain

import (
	"cmp"
	"errors"
	"fmt"
	"maps"
	"slices"
	"strings"
	"unicode"
)

var (
	ErrStudentNotFound    = errors.New("студент не найден")
	ErrCriterionNotFound  = errors.New("критерия нет в рубрикаторе")
	ErrInvalidScore       = errors.New("балл вне диапазона критерия")
	ErrEvaluationExists   = errors.New("оценка уже выставлена; используйте «Исправить оценку»")
	ErrEvaluationNotFound = errors.New("оценка не выставлена")
)

type StudentID string
type CriterionID string

type Student struct {
	id   StudentID
	name string
}

func (s Student) ID() StudentID { return s.id }
func (s Student) Name() string  { return s.name }

type Criterion struct {
	id       CriterionID
	name     string
	maxScore int
	weight   int
}

func (c Criterion) ID() CriterionID { return c.id }
func (c Criterion) Name() string    { return c.name }
func (c Criterion) MaxScore() int   { return c.maxScore }
func (c Criterion) Weight() int     { return c.weight }

type Score struct {
	points int
}

func (s Score) Points() int { return s.points }

type Evaluation struct {
	criterionID CriterionID
	score       Score
}

func (e Evaluation) CriterionID() CriterionID { return e.criterionID }
func (e Evaluation) Score() Score             { return e.score }

type rubric map[CriterionID]Criterion

func (r rubric) requireCriterion(id CriterionID) (Criterion, error) {
	criterion, ok := r[id]
	if !ok {
		return Criterion{}, fmt.Errorf("%w: %q", ErrCriterionNotFound, id)
	}
	return criterion, nil
}

func newEvaluation(r rubric, criterionID CriterionID, points int) (Evaluation, error) {
	criterion, err := r.requireCriterion(criterionID)
	if err != nil {
		return Evaluation{}, err
	}
	if points < 0 || points > criterion.maxScore {
		return Evaluation{}, fmt.Errorf("%w: %q, допустимо от 0 до %d, получено %d",
			ErrInvalidScore, criterionID, criterion.maxScore, points)
	}
	return Evaluation{criterionID: criterionID, score: Score{points: points}}, nil
}

type evaluationKey struct {
	studentID   StudentID
	criterionID CriterionID
}

type Gradebook struct {
	students    map[StudentID]Student
	rubric      rubric
	evaluations map[evaluationKey]Evaluation
}

func NewGradebook() *Gradebook { return &Gradebook{} }

func (g *Gradebook) Clone() *Gradebook {
	return &Gradebook{
		students:    maps.Clone(g.students),
		rubric:      maps.Clone(g.rubric),
		evaluations: maps.Clone(g.evaluations),
	}
}

func (g *Gradebook) AddStudent(id StudentID, name string) error {
	name = strings.TrimSpace(name)
	if !validID(string(id)) || name == "" {
		return errors.New("нужны непустое имя и ID студента без пробелов")
	}
	if _, exists := g.students[id]; exists {
		return fmt.Errorf("студент с ID %q уже есть", id)
	}
	if g.students == nil {
		g.students = make(map[StudentID]Student)
	}
	g.students[id] = Student{id: id, name: name}
	return nil
}

func (g *Gradebook) AddCriterion(id CriterionID, name string, maxScore, weight int) error {
	name = strings.TrimSpace(name)
	if !validID(string(id)) || name == "" {
		return errors.New("нужны непустое название и ID критерия без пробелов")
	}
	if maxScore <= 0 || weight <= 0 {
		return errors.New("максимум и вес критерия должны быть положительными")
	}
	if _, exists := g.rubric[id]; exists {
		return fmt.Errorf("критерий с ID %q уже есть", id)
	}
	if g.rubric == nil {
		g.rubric = make(rubric)
	}
	g.rubric[id] = Criterion{id: id, name: name, maxScore: maxScore, weight: weight}
	return nil
}

func (g *Gradebook) Student(id StudentID) (Student, error) {
	student, ok := g.students[id]
	if !ok {
		return Student{}, fmt.Errorf("%w: %q", ErrStudentNotFound, id)
	}
	return student, nil
}

func (g *Gradebook) Students() []Student {
	students := make([]Student, 0, len(g.students))
	for _, student := range g.students {
		students = append(students, student)
	}
	slices.SortFunc(students, func(a, b Student) int { return cmp.Compare(a.id, b.id) })
	return students
}

func (g *Gradebook) Criteria() []Criterion {
	criteria := make([]Criterion, 0, len(g.rubric))
	for _, criterion := range g.rubric {
		criteria = append(criteria, criterion)
	}
	slices.SortFunc(criteria, func(a, b Criterion) int { return cmp.Compare(a.id, b.id) })
	return criteria
}

func (g *Gradebook) EvaluationsFor(studentID StudentID) ([]Evaluation, error) {
	if _, err := g.Student(studentID); err != nil {
		return nil, err
	}
	evaluations := make([]Evaluation, 0)
	for _, criterion := range g.Criteria() {
		if evaluation, ok := g.evaluations[evaluationKey{studentID, criterion.id}]; ok {
			evaluations = append(evaluations, evaluation)
		}
	}
	return evaluations, nil
}

func (g *Gradebook) GiveEvaluation(studentID StudentID, criterionID CriterionID, points int) error {
	return g.setEvaluation(studentID, criterionID, points, false)
}

func (g *Gradebook) CorrectEvaluation(studentID StudentID, criterionID CriterionID, points int) error {
	return g.setEvaluation(studentID, criterionID, points, true)
}

func (g *Gradebook) setEvaluation(studentID StudentID, criterionID CriterionID, points int, correcting bool) error {
	if _, err := g.Student(studentID); err != nil {
		return err
	}
	evaluation, err := newEvaluation(g.rubric, criterionID, points)
	if err != nil {
		return err
	}
	key := evaluationKey{studentID, criterionID}
	_, exists := g.evaluations[key]
	switch {
	case exists && !correcting:
		return ErrEvaluationExists
	case !exists && correcting:
		return ErrEvaluationNotFound
	}
	if g.evaluations == nil {
		g.evaluations = make(map[evaluationKey]Evaluation)
	}
	g.evaluations[key] = evaluation
	return nil
}

func (g *Gradebook) CancelEvaluation(studentID StudentID, criterionID CriterionID) error {
	if _, err := g.Student(studentID); err != nil {
		return err
	}
	if _, err := g.rubric.requireCriterion(criterionID); err != nil {
		return err
	}
	key := evaluationKey{studentID, criterionID}
	if _, exists := g.evaluations[key]; !exists {
		return ErrEvaluationNotFound
	}
	delete(g.evaluations, key)
	return nil
}

func validID(id string) bool {
	return id != "" && strings.IndexFunc(id, func(r rune) bool {
		return unicode.IsSpace(r) || unicode.IsControl(r)
	}) == -1
}
