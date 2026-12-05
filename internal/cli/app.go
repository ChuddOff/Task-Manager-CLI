package cli

import (
	"TaskManager/internal/tasks"
	"bufio"
	"fmt"
	"os"
	"strings"
)

type App struct {
    manager *tasks.Manager
}

func splitFirstWord(str string) (string, []string) {
	wordsArr := strings.Fields(str)

	if len(wordsArr) == 0 {
		return "", []string{}
	} else if len(wordsArr) == 1 {
		return wordsArr[0], []string{}
	}

	return wordsArr[0], wordsArr[1:]
}

func (a *App) Start() {
	scanner := bufio.NewScanner(os.Stdin)
	for scanner.Scan() {
		if len(strings.Fields(scanner.Text())) == 0 {
			continue
		}
		command, details := splitFirstWord(scanner.Text())

		commands := a.commands()

		commands[command](details)
	}

	if err := scanner.Err(); err != nil {
		fmt.Println("Ошибка чтения:", err)
	}
}