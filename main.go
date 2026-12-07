package main

import (
	"TaskManager/internal/cli"
	"TaskManager/internal/tasks"
)

func main() {
	app := cli.NewApp(&tasks.Manager{})

	app.Start()
}