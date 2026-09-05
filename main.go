package main

import (
	"tocmd/app"
	"tocmd/data"
)

type stats struct {
	tasksCompleted int
	tasksPending int
	completion float64
}

type App struct {
	tasks []app.Task
	stats stats
}

var tocmd App;

func main() {
	// tasks := []app.Task{}
	tocmd.tasks = data.LoadFile()
}