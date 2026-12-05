package cli

func (a *App) commands() map[string]func([]string) {
	return map[string]func([]string){
		"add":  a.handleAdd,
		"list": a.handleList,
	}
}