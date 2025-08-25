package task

import (
	"time"
)

type Task struct {
	Priority int //from 1 to 10
	Name string
	Date time.Time
	Mark bool
}

func (t* Task) MarkDone() {
	t.Mark = !t.Mark
}