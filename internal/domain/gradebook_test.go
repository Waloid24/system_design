package domain_test

import (
	"errors"
	"testing"

	"pos/internal/domain"
)

func newGradebook(t *testing.T) *domain.Gradebook {
	t.Helper()
	book := domain.NewGradebook()
	must(t, book.AddStudent("s01", "Анна Петрова"))
	must(t, book.AddCriterion("design", "Проектирование", 10, 3))
	return book
}

func TestGiveEvaluationChecksStudentRubricAndScore(t *testing.T) {
	tests := []struct {
		name      string
		student   domain.StudentID
		criterion domain.CriterionID
		points    int
		wantErr   error
	}{
		{"zero is a score", "s01", "design", 0, nil},
		{"maximum is inclusive", "s01", "design", 10, nil},
		{"negative points", "s01", "design", -1, domain.ErrInvalidScore},
		{"over maximum", "s01", "design", 12, domain.ErrInvalidScore},
		{"unknown criterion", "s01", "review", 8, domain.ErrCriterionNotFound},
		{"unknown student", "s02", "design", 8, domain.ErrStudentNotFound},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			book := newGradebook(t)

			err := book.GiveEvaluation(tt.student, tt.criterion, tt.points)

			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("got error %v, want %v", err, tt.wantErr)
			}
			evaluations, err := book.EvaluationsFor("s01")
			must(t, err)
			if tt.wantErr != nil {
				if len(evaluations) != 0 {
					t.Fatalf("evaluation was stored after rejection: %v", evaluations)
				}
				return
			}
			if len(evaluations) != 1 || evaluations[0].Score().Points() != tt.points {
				t.Fatalf("evaluations = %v, want one evaluation with %d points", evaluations, tt.points)
			}
		})
	}
}

func TestGiveAndCorrectAreNotUpserts(t *testing.T) {
	book := newGradebook(t)

	if err := book.CorrectEvaluation("s01", "design", 8); !errors.Is(err, domain.ErrEvaluationNotFound) {
		t.Fatalf("correcting a missing evaluation: %v", err)
	}
	must(t, book.GiveEvaluation("s01", "design", 8))
	if err := book.GiveEvaluation("s01", "design", 5); !errors.Is(err, domain.ErrEvaluationExists) {
		t.Fatalf("giving a second evaluation: %v", err)
	}
	if err := book.CorrectEvaluation("s01", "design", 12); !errors.Is(err, domain.ErrInvalidScore) {
		t.Fatalf("correcting outside the score range: %v", err)
	}

	evaluations, err := book.EvaluationsFor("s01")
	must(t, err)
	if len(evaluations) != 1 || evaluations[0].Score().Points() != 8 {
		t.Fatalf("rejected changes altered the original evaluation: %v", evaluations)
	}
}

func TestCancelEvaluationAllowsGivingItAgain(t *testing.T) {
	book := newGradebook(t)
	must(t, book.GiveEvaluation("s01", "design", 8))

	must(t, book.CancelEvaluation("s01", "design"))

	evaluations, err := book.EvaluationsFor("s01")
	must(t, err)
	if len(evaluations) != 0 {
		t.Fatalf("canceled evaluation is still listed: %v", evaluations)
	}
	if err := book.CancelEvaluation("s01", "design"); !errors.Is(err, domain.ErrEvaluationNotFound) {
		t.Fatalf("canceling a missing evaluation: %v", err)
	}
	must(t, book.GiveEvaluation("s01", "design", 9))
}

func TestRubricRejectsInvalidAndDuplicateCriteria(t *testing.T) {
	book := newGradebook(t)

	for _, err := range []error{
		book.AddCriterion("design", "Другое проектирование", 7, 5),
		book.AddCriterion("review", "Защита", 0, 2),
		book.AddCriterion("review", "Защита", 20, 0),
		book.AddCriterion("review", " ", 20, 2),
	} {
		if err == nil {
			t.Fatal("invalid or duplicate criterion was accepted")
		}
	}

	criteria := book.Criteria()
	if len(criteria) != 1 || criteria[0].ID() != "design" || criteria[0].MaxScore() != 10 || criteria[0].Weight() != 3 {
		t.Fatalf("rejected changes altered the rubric: %v", criteria)
	}
}

func TestStudentIdentityIsNotTheirName(t *testing.T) {
	book := newGradebook(t)

	must(t, book.AddStudent("s02", "Анна Петрова"))
	if err := book.AddStudent("s01", "Другая Анна"); err == nil {
		t.Fatal("duplicate ID was accepted")
	}

	students := book.Students()
	if len(students) != 2 || students[0].ID() == students[1].ID() || students[0].Name() != students[1].Name() {
		t.Fatalf("want two distinct students with the same name, got %v", students)
	}
}

func must(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}
