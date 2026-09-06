package app

type urgency int
type editOptions int
type filterOptions int
type sortOptions int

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
	NoSort sortOptions = iota
	UrgeSort
	NameSort
)