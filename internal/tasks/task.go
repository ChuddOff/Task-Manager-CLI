package tasks

import "time"

type Task struct {
	title       string
	description string
	completed   bool
	priority    int64
	deadline    time.Time
	createdAt   time.Time
	updatedAt   time.Time
	completedAt time.Time
}