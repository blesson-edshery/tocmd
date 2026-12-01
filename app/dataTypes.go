package app

type urgency int
type editOptions int
type filterOptions int
type sortOptions int

const (
	Low urgency = iota
	Medium
	High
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
}
