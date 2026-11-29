package application

import "pos/internal/domain"

type ResultsFacade struct {
	reader     GradebookReader
	calculator domain.ResultCalculator
	exporter   ResultExporter
}

func NewResultsFacade(reader GradebookReader, calculator domain.ResultCalculator, exporter ResultExporter) *ResultsFacade {
	return &ResultsFacade{reader: reader, calculator: calculator, exporter: exporter}
}

func (f *ResultsFacade) OfficialResult(student domain.StudentID) (domain.Result, error) {
	return f.calculate(student, domain.OfficialResultPolicy{})
}

func (f *ResultsFacade) Progress(student domain.StudentID) (domain.Result, error) {
	return f.calculate(student, domain.ProgressPolicy{})
}

func (f *ResultsFacade) ExportFinalResults(path string) error {
	book, err := f.reader.Load()
	if err != nil {
		return err
	}
	rows := f.calculator.CalculateAll(book, domain.OfficialResultPolicy{})
	return f.exporter.Export(path, rows)
}

func (f *ResultsFacade) calculate(student domain.StudentID, policy domain.ResultPolicy) (domain.Result, error) {
	book, err := f.reader.Load()
	if err != nil {
		return domain.Result{}, err
	}
	return f.calculator.Calculate(book, student, policy)
}
