package cli

func (a *App) handleAdd(args []string) {
	a.manager.Add(args[0], args[1])
}

func (a *App) handleList(args []string) {
	a.manager.List()
}