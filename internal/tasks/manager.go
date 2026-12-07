package tasks

import (
	"time"
)

type Manager struct {
	tasks []Task
}

func (m *Manager) Add(title, description string) (bool, string) {
	for _, v := range m.tasks {
		if v.title == title {
			return false, "Назвагие уже есть"
		}
	}
	m.tasks = append(m.tasks, Task{
		title:       title,
		description: description,
		priority:    2,
		createdAt:   time.Now(),
		updatedAt:   time.Now(),
		completed:   false,
	})
	return true, ""
}

type taskList struct {
	i int64
	title string
	description string
	priority int64
	deadline time.Time
}
func (m *Manager) List() (bool, []taskList) {
	tasks := []taskList{}
	for i, v := range m.tasks {
		tasks = append(tasks, taskList{int64(i+1), v.title, v.description, v.priority, v.deadline})
	}
	return true, tasks
}