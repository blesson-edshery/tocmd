package app

import (
	// TODO: delete fmt
	"cmp"
	"fmt"
	"math/rand"
	"os"
	"slices"
	"strconv"
	"strings"
	"text/tabwriter"
	"tocmd/data"
)

// add 'a'
// "flag" to set urgency (-urg) like medium (yellow text) or high (red text)
func AddTask(taskName string, urge urgency, list *[]Task) {
	task := createTask(len(*list), taskName, urge)
	*list = append(*list, task)
	data.SaveFile()
}

// "complete" or "done"
// by taskID or name
func CompleteTask(targetId int, list *[]Task) {
	if !taskExists(targetId, len(*list)) {
		// TODO:
		fmt.Printf("Throw no task found error here")
	}
	(*list)[targetId].completed = true
	data.SaveFile()
}

// peek - next n items in list numerically and with highest priority,
func PeekTasks(list []Task, num int) []Task {
	return list[:num]
}

// list
// ls or v or "view" or "list"
// as enum "today" (-to), "tomorrow" (-tom), or by group (-group_name)
func ListTasks(taskList []Task, filter TaskFilter, sort *sortOptions) {
	var list []Task

	switch filter.filterType {
	case FilterUrge:
		list = filterListByUrgency(taskList, filter.urge)
	case NoFilter:
		list = slices.Clone(taskList)
	default:
		list = filterListPending(taskList)
	}

	switch *sort {
	case UrgeSort:
		list = sortListByUrgency(list)
	case NameSort:
		list = sortListByName(list)
	}

	PrintTableToConsole(CreateTaskTable(list))
}

// delete
// "delete" or "-d"
// by taskID or name
func DeleteTask(targetId int, list *[]Task) {
	if !taskExists(targetId, len(*list)) {
		// TODO:
		fmt.Printf("Throw no task found error here")
	}
	*list = slices.Delete(*list, targetId, targetId+1)
	data.SaveFile()
}

func ClearAllTasks(list *[]Task, completedOnly bool) {
	if completedOnly {
		*list = filterListCompleted(*list)
	} else {
		*list = []Task{}
	}
	data.SaveFile()
}

// HELPER FUNCTIONS

// TODO: Implement table printing to console.
func PrintTableToConsole(table table) {
	fmt.Print("\n")
	writer := tabwriter.NewWriter(os.Stdout, 10, 0, 2, ' ', 0)
	fmt.Fprintln(writer, strings.Join(table.headers, "\t"))

	for _, row := range table.rows {
		fmt.Fprintln(writer, strings.Join(row, "\t"))
	}
	fmt.Print("\n")

	writer.Flush()
}

func CreateTaskTable(list []Task) table {
	var outputTable table
	outputTable.headers = []string{"Status", "ID", "Name", "Urgency"}
	for _, task := range list {
		completionStatus := "[ ]"
		if task.completed {
			completionStatus = "[X]"
		}
		outputTable.rows = append(outputTable.rows, []string{completionStatus, strconv.Itoa(task.Id), task.name, getTaskUrgency(task.urge)})
	}

	return outputTable
}

// func CreateGroupTable(groups []string) {

// }

// return random task ID between 0 and size - 1
func GetRandomTaskId(list []Task) int {
	return rand.Intn(len(list))
}

func createTask(Id int, name string, urge urgency) Task {
	return Task{Id: Id, name: name, completed: false, urge: urge}
}

func getTaskUrgency(u urgency) string {
	switch u {
	case Medium:
		return "Medium"
	case High:
		return "High"
	default:
		return "Low"
	}
}

func taskExists(targetId int, listLength int) bool {
	// return slices.IndexFunc(*list, func (t Task) bool { return t.Id == targetId }) != -1
	return targetId >= 0 && targetId < listLength
	// TODO: throw error instead -- "validateTaskId()"
}

// set -c (set a custom command to invoke program instead of default "tocmd")

func filterListPending(list []Task) []Task {
	return listFilter(list, func(t Task) bool { return !t.completed })
}

func filterListCompleted(list []Task) []Task {
	return listFilter(list, func(t Task) bool { return t.completed })
}

func filterListByUrgency(list []Task, urge urgency) []Task {
	return listFilter(list, func(t Task) bool { return t.urge == urge })
}

func sortListByUrgency(list []Task) []Task {
	slices.SortStableFunc(list, func(a, b Task) int { return cmp.Compare(a.urge, b.urge) })
	return list
}

func sortListByName(list []Task) []Task {
	slices.SortStableFunc(list, func(a, b Task) int { return cmp.Compare(a.name, b.name) })
	return list
}

func listFilter[T any](list []T, predicate func(T) bool) []T {
	var result []T
	for _, e := range list {
		if predicate(e) {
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
