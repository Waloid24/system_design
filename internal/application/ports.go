package application

import "pos/internal/domain"

type GradebookReader interface {
	// Load returns a snapshot. Changes become visible only after Save.
	Load() (*domain.Gradebook, error)
}

type GradebookWriter interface {
	Save(*domain.Gradebook) error
}

type ResultExporter interface {
	Export(path string, rows []domain.StudentResult) error
}
