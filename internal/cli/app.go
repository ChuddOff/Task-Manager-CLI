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

func NewApp(manager *tasks.Manager) *App {
	return &App{
		manager: manager,
	}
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
	commands := a.commands()

	for scanner.Scan() {
		if len(strings.Fields(scanner.Text())) == 0 {
			continue
		}
		command, details := splitFirstWord(scanner.Text())

		if handler, ok := commands[command]; ok {
			handler(details)
		} else {
			fmt.Println("Неизвестная команда")
		}
		
	}

	if err := scanner.Err(); err != nil {
		fmt.Println("Ошибка чтения:", err)
	}
}