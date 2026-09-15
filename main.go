package main

import (
	"fmt"
	"os"
	"slices"
	"strconv"
	"tocmd/app"
)

type stats struct {
	tasksCompleted int
	tasksPending   int
	completion     float64
}

type App struct {
	tasks []app.Task
	stats stats
	settings app.Settings
}

type userArg struct {
	flag string
	value string
}

var tocmd App

func main() {
	initiliseApp()

	var inputArgs []userArg

	for {
		fmt.Printf("Enter command: ")
		args := os.Args[1:]
		if !validateUserArguments(args, &inputArgs) {
			continue
		}
		
		switch args[0] {
		case "add":
			taskName := args[1]
			if findArgFlagIndex(inputArgs, "-u") == -1 {

			}
			app.AddTask(taskName, app.High, &tocmd.tasks)
		case "ls":
			app.PrintTableToConsole(app.CreateTaskTable(tocmd.tasks))
		case "set":

		}

	}
}

func initiliseApp() {
	tocmd.tasks = []app.Task{}
}


func validateUserArguments(args []string, inputArgs *[]userArg) bool {
	for i := 2; i < len(args); i++ {
		switch args[i] {
		case "-u":
			var urgency int;
			if i + 1 >= len(args) {
				//TODO: print errors
				return false
			}
			urgency, err := strconv.Atoi(args[i+1])
			if (err != nil) {
				return false
			}

			if urgency < int(app.Low) || urgency > int(app.High) {
				return false
			}
			*inputArgs = append(*inputArgs, userArg{"-u", strconv.Itoa(urgency)})

		case "finish":
			if i + 1 >= len(args) {
				//TODO: print errors
				return false
			}

			id, err := strconv.Atoi(args[i+1])
			if (err != nil) {
				return false
			}

			if id < 0 || id >= len(tocmd.tasks) {
				return false
			}
			
		}
	}
	return true
}

func validateArgOptions(args []string, argument string) {
	switch argument {
	case "add":
		// TODO
	case "del":
		// todo
	case "clear":

	case "comp":

	case "ls":
		// todo
	case "set":
		// TODO
	case "help":
		// todo
	case "stat":
		// todo
	default:
		// invalid
	}
}

func findArgFlagIndex(inputArgs []userArg, flag string) int {
	return slices.IndexFunc(inputArgs, func (arg userArg) bool { return arg.flag == flag })
}
