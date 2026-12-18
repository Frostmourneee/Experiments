// app.Execute(command)
// vs
// command.Execute(app)
package app

import (
	"fmt"
	"io"
	"os"
)

type Application struct {
	dictPath string
	input    io.Reader
	output   io.Writer
}

func (app *Application) find(str string) error {
	panic("unimplemented")
}

func (app *Application) remove(ids []ItemID) error {
	panic("unimplemented")
}

func (app *Application) change(id ItemID) error {
	panic("unimplemented")
}

func (app *Application) add(term TermString, expl ExplString) error {
	panic("unimplemented")
}

func (app *Application) show() error {
	panic("unimplemented")
}

func NewApplication(path string, r io.Reader, w io.Writer) (*Application, error) {
	app := &Application{
		dictPath: path,
		input:    r,
		output:   w,
	}

	if err := app.ensureFile(); err != nil {
		return nil, err
	}

	return app, nil
}

func (app *Application) ensureFile() error {
	if err := os.MkdirAll(app.dictPath, 0o700); err != nil {
		return fmt.Errorf("can't create a data dir %w", err)
	}

	f, err := os.OpenFile(app.dictPath, os.O_RDONLY|os.O_CREATE, 0o600)
	if err != nil {
		return fmt.Errorf("can't create a file %w", err)
	}
	defer f.Close()

	return nil
}
