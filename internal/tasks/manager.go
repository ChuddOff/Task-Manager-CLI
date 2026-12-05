package tasks

import (
	"fmt"
	"time"
)

type Manager struct {
	tasks []Task
}

func (m *Manager) Add(title, description string) {
	m.tasks = append(m.tasks, Task{
		title:       title,
		description: description,
		priority:    2,
		createdAt:   time.Now(),
		updatedAt:   time.Now(),
		completed:   false,
	})
	fmt.Println("Задача успешно созщдана")
}

func (m *Manager) List() {
	for i, v := range m.tasks {
		fmt.Printf("%d: %s, %s, %d, %s\n", i+1, v.title, v.description, v.priority, v.createdAt.Format("02.01.2006 15:04:05"))
	}
}