package infrastructure_test

import (
	"testing"

	"pos/internal/domain"
	"pos/internal/infrastructure"
)

func TestInMemoryGradebookRepositoryStoresSnapshots(t *testing.T) {
	repo := infrastructure.NewInMemoryGradebookRepository()
	book := domain.NewGradebook()
	check(t, book.AddStudent("s01", "Анна Петрова"))
	check(t, book.AddCriterion("design", "Проектирование", 10, 3))
	check(t, book.GiveEvaluation("s01", "design", 8))
	check(t, repo.Save(book))

	check(t, book.CorrectEvaluation("s01", "design", 7))
	loaded, err := repo.Load()
	check(t, err)
	check(t, loaded.CancelEvaluation("s01", "design"))
	stored, err := repo.Load()
	check(t, err)

	evaluations, err := stored.EvaluationsFor("s01")
	check(t, err)
	if len(evaluations) != 1 || evaluations[0].Score().Points() != 8 {
		t.Fatalf("unsaved changes leaked into the repository: %v", evaluations)
	}
}

func check(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}
