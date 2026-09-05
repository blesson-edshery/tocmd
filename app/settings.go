package app

type urgency int

const (
	normal urgency = iota
	medium
	high
)

type settings struct {

}