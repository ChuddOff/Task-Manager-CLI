package cli

import (
	"TaskManager/internal/tasks"
	"fmt"
	"time"
)

func add(tasks *[]tasks.Task, title, description string) {
	*tasks = append(*tasks, tasks.Task{
		title:       title,
		description: description,
		priority:    2,
		createdAt:   time.Now(),
		updatedAt:   time.Now(),
		completed:   false,
	})
	fmt.Println("Задача успешно созщдана")
}

func list(tasks []tasks.Task) {
	for i, v := range tasks {
		fmt.Printf("%d: %s, %s, %d, %s\n", i+1, v.title, v.description, v.priority, v.createdAt.Format("02.01.2006 15:04:05"))
	}
}