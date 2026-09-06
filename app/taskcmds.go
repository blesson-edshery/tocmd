package app

import (
	// TODO: delete fmt
	"fmt"
	"cmp"
	"slices"
	"tocmd/data"
)

func createTask(Id int, name string, urge urgency) Task {
	return Task{Id: Id, name: name, completed: false, urge: urge}
}

func AddTask(taskName string, urge urgency, list *[]Task) {
	task := createTask(len(*list), taskName, urge)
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
func ListTasks(taskList []Task, filter TaskFilter, sort sortOptions) {
	var list []Task

	switch filter.filterType {
	case FilterUrge:
		list = filterListByUrgency(taskList, filter.urge)
	case NoFilter:
		list = slices.Clone(taskList)
	default:
		list = filterListPending(taskList)
	}

	switch sort {
	case UrgeSort:
		list = sortListByUrgency(list)
	case NameSort:
		list = sortListByName(list)
	}

	printList(list)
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
	data.SaveFile()
}

func ClearAllTasks(list *[]Task) {
	*list = []Task{}
	data.SaveFile()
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
	data.SaveFile()
}

func taskExists(targetId int, listLength int) bool {
	// return slices.IndexFunc(*list, func (t Task) bool { return t.Id == targetId }) != -1
	return targetId >= 0 && targetId < listLength
	// TODO: throw error instead -- "validateTaskId()"
}

// set -c (set a custom command to invoke program instead of default "tocmd")


func filterListPending(list []Task) []Task {
	return listFilter(list, func(t Task) bool { return !t.completed})
}

func filterListByUrgency(list []Task, urge urgency) []Task {
	return listFilter(list, func(t Task) bool { return t.urge == urge })
}

func sortListByUrgency(list []Task) []Task {
	slices.SortStableFunc(list, func(a, b Task) int { return cmp.Compare(a.urge, b.urge)})
	return list
}

func sortListByName(list []Task) []Task {
	slices.SortStableFunc(list, func(a, b Task) int { return cmp.Compare(a.name, b.name)})
	return list
}

// TODO: tabulate
func printList(list []Task) {

}

func listFilter[T any](list []T, predicate func(T) bool) []T {
	var result []T
	for _, e := range list {
		if (predicate(e)) {
			result = append(result, e)
		}
	}
	return result
}


// help
// arguments - command name, no arguments then display full help page.
func Help() {
	
}

// task completion stats for today / this week
func Stats() {

}