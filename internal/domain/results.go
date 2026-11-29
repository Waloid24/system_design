package domain

type ResultStatus string

const (
	NoCriteria  ResultStatus = "no_criteria"
	Incomplete  ResultStatus = "incomplete"
	Provisional ResultStatus = "provisional"
	Final       ResultStatus = "final"
)

type Result struct {
	status   ResultStatus
	assessed int
	criteria int
	percent  float64
}

func (r Result) Status() ResultStatus { return r.status }
func (r Result) Coverage() (int, int) { return r.assessed, r.criteria }

func (r Result) Percentage() (float64, bool) {
	return r.percent, r.status == Final || r.status == Provisional
}

type assessmentSummary struct {
	assessed       int
	criteria       int
	assessedWeight float64
	totalWeight    float64
	weightedPoints float64
}

type ResultPolicy interface {
	calculate(assessmentSummary) (ResultStatus, float64)
}

type OfficialResultPolicy struct{}

func (OfficialResultPolicy) calculate(s assessmentSummary) (ResultStatus, float64) {
	if s.assessed != s.criteria {
		return Incomplete, 0
	}
	return Final, 100 * (s.weightedPoints / s.totalWeight)
}

type ProgressPolicy struct{}

func (ProgressPolicy) calculate(s assessmentSummary) (ResultStatus, float64) {
	if s.assessed == 0 {
		return Incomplete, 0
	}
	return Provisional, 100 * (s.weightedPoints / s.assessedWeight)
}

type ResultCalculator struct{}

func (ResultCalculator) Calculate(book *Gradebook, studentID StudentID, policy ResultPolicy) (Result, error) {
	if _, err := book.Student(studentID); err != nil {
		return Result{}, err
	}
	return calculateResult(book, studentID, book.Criteria(), policy), nil
}

func (ResultCalculator) CalculateAll(book *Gradebook, policy ResultPolicy) []StudentResult {
	students, criteria := book.Students(), book.Criteria()
	results := make([]StudentResult, 0, len(students))
	for _, student := range students {
		results = append(results, StudentResult{
			Student: student,
			Result:  calculateResult(book, student.id, criteria, policy),
		})
	}
	return results
}

type StudentResult struct {
	Student Student
	Result  Result
}

func calculateResult(book *Gradebook, studentID StudentID, criteria []Criterion, policy ResultPolicy) Result {
	if len(criteria) == 0 {
		return Result{status: NoCriteria}
	}
	summary := assessmentSummary{criteria: len(criteria)}
	for _, criterion := range criteria {
		weight := float64(criterion.weight)
		summary.totalWeight += weight
		if evaluation, ok := book.evaluations[evaluationKey{studentID, criterion.id}]; ok {
			summary.assessed++
			summary.assessedWeight += weight
			summary.weightedPoints += weight * (float64(evaluation.score.points) / float64(criterion.maxScore))
		}
	}
	status, percent := policy.calculate(summary)
	return Result{status: status, assessed: summary.assessed, criteria: summary.criteria, percent: percent}
}
