package app

type Command interface {
	Execute(*Application) error
}

type ShowCommand struct{}

func NewShowCommand() ShowCommand {
	return ShowCommand{}
}

func (sc ShowCommand) Execute(app *Application) error {
	return app.show()
}

type AddCommand struct {
	term TermString
	expl ExplString
}

func NewAddCommand(t TermString, e ExplString) AddCommand {
	return AddCommand{term: t, expl: e}
}

func (ac AddCommand) Execute(app *Application) error {
	return app.add(ac.term, ac.expl)
}

type ChangeCommand struct {
	id ItemID
}

func NewChangeCommand(id ItemID) ChangeCommand {
	return ChangeCommand{id: id}
}

func (cc ChangeCommand) Execute(app *Application) error {
	return app.change(cc.id)
}

type RemoveCommand struct {
	ids []ItemID
}

func NewRemoveCommand(ids []ItemID) RemoveCommand {
	return RemoveCommand{ids: ids}
}

func (rc RemoveCommand) Execute(app *Application) error {
	return app.remove(rc.ids)
}

type FindCommand struct {
	str string
}

func NewFindCommand(str string) FindCommand {
	return FindCommand{str: str}
}

func (fc FindCommand) Execute(app *Application) error {
	return app.find(fc.str)
}
