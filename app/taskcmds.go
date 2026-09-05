package app

import (
	// TODO: delete fmt
	"fmt"
	"slices"
	"tocmd/data"
)

type Task struct {
	Id int
	Name string
	completed bool
}

func createTask(Id int, name string) Task {
	return Task{Id: Id, Name: name, completed: false}
}

func AddTask(taskName string, list *[]Task) {
	task := createTask(len(*list), taskName)
	*list = append(*list, task)
	data.SaveFile()
}
// add 'a'
// "flag" to set urgency (-urg) like medium (yellow text) or high (red text)
// flag -g to set group

// peek - next item in list numerically and with highest priority, 
func PeekTask(list []Task) Task {
	return list[0]
}

//list
// ls or v or "view" or "list"
// as enum "today" (-to), "tomorrow" (-tom), or by group (-group_name)
func ListTasks(list []Task, filter int) {

}



// delete
// "delete" or "-d"
// by taskID or name
func DeleteTask(targetId int, list *[]Task) {
	if (!taskExists(targetId, len(*list))) {
		// TODO:
		fmt.Printf("Throw no task found error here")
	}
	*list = slices.Delete(*list, targetId, targetId+1)
}

func ClearAllTasks(list *[]Task) {
	*list = []Task{}
}

//complete
// "complete" or "done"
// by taskID or name
func CompleteTask(targetId int, list *[]Task) {
	if (!taskExists(targetId, len(*list))) {
		// TODO:
		fmt.Printf("Throw no task found error here")
	}
	(*list)[targetId].completed = true
}

func taskExists(targetId int, listLength int) bool {
	// return slices.IndexFunc(*list, func (t Task) bool { return t.Id == targetId }) != -1
	return targetId >= 0 && targetId < listLength
	// TODO: throw error instead -- "validateTaskId()"
}

// set -c (set a custom command to invoke program instead of default "tocmd")

// help
// arguments - command name, no arguments then display full help page.
func Help() {

}

// task completion stats for today / this week
func Stats() {

}