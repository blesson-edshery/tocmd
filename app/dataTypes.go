package app

type urgency int
type tableType int
type editOptions int
type filterOptions int
type sortOptions int

const (
	Low urgency = iota
	Medium
	High
)

const (
	TaskTable tableType = iota
	GroupTable
)

const (
	EditName editOptions = iota
	EditUrge
	EditorderInList
)

const (
	FilterPending filterOptions = iota
	FilterUrge
	NoFilter
)

const (
	UrgeSort sortOptions = iota
	NameSort
)

type Task struct {
	Id int
	name string
	completed bool
	urge urgency
}

type TaskFilter struct {
	filterType filterOptions
	urge urgency
}

type table struct {
	headers []string
	rows [][]string
	tabletype tableType
}

type Settings struct {
	autoDelete bool
	taskFocus bool
	colours CLIcolours
	commands Commands
}

type CLIcolours struct {
	lowUrge int
	medUrge int
	highUrge int
}

type Commands struct {
	add string
	delete string
	complete string
	list string
	settings string
	clear string
	randomTask string
	help string
	stat string
}
