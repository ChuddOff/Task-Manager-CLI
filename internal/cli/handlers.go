package cli

commandsMap := map[string]func([]string) {
	"add": add,
	"list": list,
}