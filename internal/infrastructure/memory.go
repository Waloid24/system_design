package infrastructure

import "pos/internal/domain"

type InMemoryGradebookRepository struct {
	book *domain.Gradebook
}

func NewInMemoryGradebookRepository() *InMemoryGradebookRepository {
	return &InMemoryGradebookRepository{book: domain.NewGradebook()}
}

func (r *InMemoryGradebookRepository) Load() (*domain.Gradebook, error) {
	return r.book.Clone(), nil
}

func (r *InMemoryGradebookRepository) Save(book *domain.Gradebook) error {
	r.book = book.Clone()
	return nil
}
