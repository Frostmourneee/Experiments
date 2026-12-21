package app

type Command interface {
	Execute(*Application) error
}

type ShowCommand struct{}
type AddCommand struct {
	term TermString
	expl ExplString
}
type ChangeCommand struct {
	id ItemID
}
type RemoveCommand struct {
	ids []ItemID
}

type FindCommand struct {
	str string
}

func NewShowCommand() ShowCommand {
	return ShowCommand{}
}
func NewAddCommand(t TermString, e ExplString) AddCommand {
	return AddCommand{term: t, expl: e}
}
func NewChangeCommand(id ItemID) ChangeCommand {
	return ChangeCommand{id: id}
}
func NewRemoveCommand(ids []ItemID) RemoveCommand {
	return RemoveCommand{ids: ids}
}
func NewFindCommand(str string) FindCommand {
	return FindCommand{str: str}
}

func (sc ShowCommand) Execute(app *Application) error {
	return app.show()
}
func (ac AddCommand) Execute(app *Application) error {
	return app.add(ac.term, ac.expl)
}
func (cc ChangeCommand) Execute(app *Application) error {
	return app.change(cc.id)
}
func (rc RemoveCommand) Execute(app *Application) error {
	return app.remove(rc.ids)
}
func (fc FindCommand) Execute(app *Application) error {
	return app.find(fc.str)
}
