package domain_test

import (
	"math"
	"testing"

	"pos/internal/domain"
)

func TestWeightedOfficialResultFollowsCurrentEvaluations(t *testing.T) {
	book := newGradebook(t)
	must(t, book.AddCriterion("review", "Защита", 20, 2))
	must(t, book.GiveEvaluation("s01", "design", 8))
	must(t, book.GiveEvaluation("s01", "review", 18))
	calculator := domain.ResultCalculator{}
	official := domain.OfficialResultPolicy{}

	result, err := calculator.Calculate(book, "s01", official)
	must(t, err)
	assertResult(t, result, domain.Final, 2, 2, 84, true)

	must(t, book.CorrectEvaluation("s01", "design", 7))
	result, err = calculator.Calculate(book, "s01", official)
	must(t, err)
	assertResult(t, result, domain.Final, 2, 2, 78, true)

	must(t, book.CancelEvaluation("s01", "review"))
	result, err = calculator.Calculate(book, "s01", official)
	must(t, err)
	assertResult(t, result, domain.Incomplete, 1, 2, 0, false)

	result, err = calculator.Calculate(book, "s01", domain.ProgressPolicy{})
	must(t, err)
	assertResult(t, result, domain.Provisional, 1, 2, 70, true)
}

func TestZeroScoreIsNotMissingAndNewCriterionMakesResultIncomplete(t *testing.T) {
	book := newGradebook(t)
	must(t, book.GiveEvaluation("s01", "design", 0))
	calculator := domain.ResultCalculator{}
	official := domain.OfficialResultPolicy{}

	result, err := calculator.Calculate(book, "s01", official)
	must(t, err)
	assertResult(t, result, domain.Final, 1, 1, 0, true)

	must(t, book.AddCriterion("review", "Защита", 20, 2))
	result, err = calculator.Calculate(book, "s01", official)
	must(t, err)
	assertResult(t, result, domain.Incomplete, 1, 2, 0, false)
}

func TestProgressUsesWeightsOfAssessedCriteriaOnly(t *testing.T) {
	book := newGradebook(t)
	must(t, book.AddCriterion("review", "Защита", 20, 2))
	must(t, book.AddCriterion("report", "Отчёт", 5, 1))
	must(t, book.GiveEvaluation("s01", "design", 8))
	must(t, book.GiveEvaluation("s01", "review", 18))

	result, err := (domain.ResultCalculator{}).Calculate(book, "s01", domain.ProgressPolicy{})

	must(t, err)
	assertResult(t, result, domain.Provisional, 2, 3, 84, true)
}

func TestPoliciesHandleEmptyRubricAndNoEvaluations(t *testing.T) {
	for name, policy := range map[string]domain.ResultPolicy{
		"official": domain.OfficialResultPolicy{},
		"progress": domain.ProgressPolicy{},
	} {
		t.Run(name, func(t *testing.T) {
			book := domain.NewGradebook()
			must(t, book.AddStudent("s01", "Анна Петрова"))
			calculator := domain.ResultCalculator{}

			result, err := calculator.Calculate(book, "s01", policy)
			must(t, err)
			assertResult(t, result, domain.NoCriteria, 0, 0, 0, false)

			must(t, book.AddCriterion("design", "Проектирование", 10, 3))
			result, err = calculator.Calculate(book, "s01", policy)
			must(t, err)
			assertResult(t, result, domain.Incomplete, 0, 1, 0, false)
		})
	}
}

func assertResult(t *testing.T, result domain.Result, status domain.ResultStatus, assessed, criteria int, percent float64, hasPercent bool) {
	t.Helper()
	gotAssessed, gotCriteria := result.Coverage()
	if result.Status() != status || gotAssessed != assessed || gotCriteria != criteria {
		t.Fatalf("got %s (%d/%d), want %s (%d/%d)", result.Status(), gotAssessed, gotCriteria, status, assessed, criteria)
	}
	got, ok := result.Percentage()
	if ok != hasPercent || (ok && !(math.Abs(got-percent) < 1e-9)) {
		t.Fatalf("percentage = (%v, %t), want (%v, %t)", got, ok, percent, hasPercent)
	}
}
