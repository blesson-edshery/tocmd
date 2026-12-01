package app

import (
	// TODO: delete fmt
	"cmp"
	"errors"
	"fmt"
	"math/rand"
	"os"
	"slices"
	"strconv"
	"strings"
	"text/tabwriter"
)

type CommandFunc func(list *[]Task, args []string) error

var commands = map[string]CommandFunc{
	"x": func(list *[]Task, args []string) error {
		if (len(args) < 1) { return errors.New("usage: x <taskId>") }
		id, err := strconv.Atoi(args[0])
		if (err != nil) { return fmt.Errorf("invalid task ID: %w", err)}
		CompleteTask(id, list)
		return nil
	},

	"a": func(list *[]Task, args []string) error { return nil },
	"l": func(list *[]Task, args []string) error { return nil },
	
	"p": func(list *[]Task, args []string) error {
		fmt.Println(PeekTasks(*list)); 
		return nil
	},
	
	"d": func(list *[]Task, args []string) error {
		if (len(args) < 1) { return errors.New("usage: d <taskId>") }
		id, err := strconv.Atoi(args[0])
		if (err != nil) { return fmt.Errorf("invalid task ID: %w", err)}
		DeleteTask(id, list)
		return nil
	},

	"clear": func(list *[]Task, args []string) error {
		if (len(args) < 1) { return errors.New("usage: c <taskId>") }
		// TODO: get the actual boolean argument
		ClearAllTasks(list, true)
		fmt.Println("Cleared tasks")
		return nil
	},

	"v": func(list *[]Task, args []string) error {
		PrintTableToConsole(CreateTaskTable(*list))
		return nil
	},

	"u": func(list *[]Task, args []string) error { return nil },
}

// add 'a'
// "flag" to set urgency (-urg) like medium (yellow text) or high (red text)
func AddTask(taskName string, urge urgency, list *[]Task) {
	task := createTask(len(*list), taskName, urge)
	*list = append(*list, task)
}

// "complete" or "done"
// by taskID or name
func CompleteTask(targetId int, list *[]Task) {
	if !taskExists(targetId, len(*list)) {
		// TODO:
		fmt.Printf("Throw no task found error here")
	}
	(*list)[targetId].completed = true
}

// peek - next n items in list numerically and with highest priority,
func PeekTasks(list []Task) Task {
	return list[0];
}

// TODO: view task table in console, default view is pending tasks only (sorting?)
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
}

// For safety, by default it should delete only completed tasks
func ClearAllTasks(list *[]Task, completedOnly bool) {
	if completedOnly {
		*list = filterListCompleted(*list)
	} else {
		*list = []Task{}
	}
}

// This allows to revert to previous state. At present for simplicity's sake, we do not undo further than one action.
// We'd need a backup list of the state of the app's task list
// TODO: This function (signature) needs to be reworked to fit into the command map
func undoAction(list *[]Task, backup *[]Task) {
	*list = *backup
}

// TODO: Implement table printing to console.
// Print the task table to the console, as originally added to the list.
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

// HELPER FUNCTIONS

func CreateTaskTable(list []Task) table {
	var outputTable table
	outputTable.headers = []string{"Status", "ID", "Name", "Urgency"}
	for _, task := range list {
		completionStatus := "[ ]"
		if task.completed {
			completionStatus = "[X]"
		}
		outputTable.rows = append(outputTable.rows, []string{completionStatus, strconv.Itoa(task.Id), task.name, getUrgencyString(task.urge)})
	}

	return outputTable
}


// return random task ID between 0 and size - 1
func GetRandomTaskId(list []Task) int {
	return rand.Intn(len(list))
}

func createTask(Id int, name string, urge urgency) Task {
	return Task{Id: Id, name: name, completed: false, urge: urge}
}

func getUrgencyString(u urgency) string {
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