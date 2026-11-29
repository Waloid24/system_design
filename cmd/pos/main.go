package main

import (
	"fmt"
	"io"
	"os"

	"go.uber.org/dig"

	"pos/internal/application"
	"pos/internal/console"
	"pos/internal/domain"
	"pos/internal/infrastructure"
)

func main() {
	if err := run(os.Stdin, os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, "Не удалось выполнить приложение:", err)
		os.Exit(1)
	}
}

func run(input io.Reader, output io.Writer) error {
	container := dig.New()
	if err := container.Provide(infrastructure.NewInMemoryGradebookRepository,
		dig.As(new(application.GradebookReader), new(application.GradebookWriter))); err != nil {
		return err
	}
	for _, constructor := range []any{
		func() application.ResultExporter { return infrastructure.CSVResultExporter{} },
		func() domain.ResultCalculator { return domain.ResultCalculator{} },
		application.NewGradebookService,
		application.NewResultsFacade,
		console.New,
	} {
		if err := container.Provide(constructor); err != nil {
			return err
		}
	}
	return container.Invoke(func(cli *console.Console) error {
		return cli.Run(input, output)
	})
}
