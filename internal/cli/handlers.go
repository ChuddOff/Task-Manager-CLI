package cli

import "fmt"

func (a *App) handleAdd(args []string) {
	if len(args) >= 2 {
		ok, err := a.manager.Add(args[0], args[1])
		if ok {
			fmt.Println(err)
		} else {
			fmt.Println("Задача успешно созщдана")
		}
	} else {
		fmt.Println("Неверный формат")
	}
}

func (a *App) handleList(args []string) {
	ok, tasks := a.manager.List()
	if ok {
		for _, task := range tasks {
			fmt.Printf("%d: %s, %s, %d, %s\n", task.i+1, task.title, task.description, task.priority, task.deadline.Format("02.01.2006 15:04:05"))
		}
	}
}