package main

import (
	"TaskManager/internal/tasks"
	"bufio"
	"fmt"
	"os"
	"strings"
)

func splitFirstWord(str string) (string, string) {
	wordsArr := strings.Fields(str)

	if len(wordsArr) == 0 {
		return "", ""
	} else if len(wordsArr) == 1 {
		return wordsArr[0], ""
	}

	return wordsArr[0], strings.Join(wordsArr[1:], " ")
}

func main() {
	tasks := []tasks.Task{}
	scanner := bufio.NewScanner(os.Stdin)
	for scanner.Scan() {
		if len(strings.Fields(scanner.Text())) == 0 {
			continue
		}
		command, details := splitFirstWord(scanner.Text())

		if command == "add" {
			name, description := splitFirstWord(details)
			if name == "" || description == "" {
				fmt.Println("Введите правильно: add [имя] [описание]")
				continue
			}
			add(&tasks, name, description)
		} else if command == "list" {
			list(tasks)
		} else if command == "exit" {
			break
		}
	}

	if err := scanner.Err(); err != nil {
		fmt.Println("Ошибка чтения:", err)
	}
}