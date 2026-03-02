package main

type State bool

const (
	Dead  State = false
	Alive State = true
)

type Cell struct {
	State State
}
