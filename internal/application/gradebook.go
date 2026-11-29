package application

import "pos/internal/domain"

type GradebookService struct {
	reader GradebookReader
	writer GradebookWriter
}

func NewGradebookService(reader GradebookReader, writer GradebookWriter) *GradebookService {
	return &GradebookService{reader: reader, writer: writer}
}

func (s *GradebookService) AddStudent(id domain.StudentID, name string) error {
	return s.change(func(book *domain.Gradebook) error {
		return book.AddStudent(id, name)
	})
}

func (s *GradebookService) AddCriterion(id domain.CriterionID, name string, maxScore, weight int) error {
	return s.change(func(book *domain.Gradebook) error {
		return book.AddCriterion(id, name, maxScore, weight)
	})
}

func (s *GradebookService) GiveEvaluation(student domain.StudentID, criterion domain.CriterionID, points int) error {
	return s.change(func(book *domain.Gradebook) error {
		return book.GiveEvaluation(student, criterion, points)
	})
}

func (s *GradebookService) CorrectEvaluation(student domain.StudentID, criterion domain.CriterionID, points int) error {
	return s.change(func(book *domain.Gradebook) error {
		return book.CorrectEvaluation(student, criterion, points)
	})
}

func (s *GradebookService) CancelEvaluation(student domain.StudentID, criterion domain.CriterionID) error {
	return s.change(func(book *domain.Gradebook) error {
		return book.CancelEvaluation(student, criterion)
	})
}

func (s *GradebookService) Students() ([]domain.Student, error) {
	book, err := s.reader.Load()
	if err != nil {
		return nil, err
	}
	return book.Students(), nil
}

func (s *GradebookService) Criteria() ([]domain.Criterion, error) {
	book, err := s.reader.Load()
	if err != nil {
		return nil, err
	}
	return book.Criteria(), nil
}

func (s *GradebookService) EvaluationsFor(student domain.StudentID) ([]domain.Evaluation, error) {
	book, err := s.reader.Load()
	if err != nil {
		return nil, err
	}
	return book.EvaluationsFor(student)
}

func (s *GradebookService) change(operation func(*domain.Gradebook) error) error {
	book, err := s.reader.Load()
	if err != nil {
		return err
	}
	if err := operation(book); err != nil {
		return err
	}
	return s.writer.Save(book)
}
