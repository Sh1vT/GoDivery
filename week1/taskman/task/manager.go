package task

import (
	"fmt"
	"time"
	"sort"
	"encoding/json"
	"os"
)

type Manager struct {
	Tasks []Task
}

func (m* Manager) AddTask(name string, priority int) {
	if priority==0 {
		priority=5
	}
	date := time.Now()
	newTask := Task{
		Priority: priority,
		Name: name,
		Date: date,
		Mark: false,
	}
	m.Tasks = append(m.Tasks, newTask)
	fmt.Println("New Task Added x_x")
}

func (m* Manager) ListTask () {
	n := len(m.Tasks)
	for i :=0; i<n; i++ {
		task := m.Tasks[i]
		if task.Mark {
			fmt.Print("[x] ")
		} else{
			fmt.Print("[ ] ")
		}
		fmt.Print(task.Name+" "+task.Date.Format("02 Jan 15:04")+"\n")
	}
}

func (m* Manager) ListTaskByPriority () {
	copyTasks := make([]Task, len(m.Tasks))
	copy(copyTasks, m.Tasks)
	sort.Slice(
		copyTasks,
		func(i, j int) bool {
			return copyTasks[j].Priority<copyTasks[i].Priority
		},
	)
	n := len(copyTasks)
	for i :=0; i<n; i++ {
		task := copyTasks[i]
		if task.Mark {
			fmt.Print("[x] ")
		} else{
			fmt.Print("[ ] ")
		}
		fmt.Print(task.Name+" "+task.Date.Format("02 Jan 15:04")+"\n")
	}
}

func (m* Manager) DeleteTask (i int) {
	if i<0 || i>=len(m.Tasks) {
		fmt.Println("Index out of bound o\\ _ /o")
		return
	}
	m.Tasks = append(m.Tasks[:i], m.Tasks[i+1:]...)
	fmt.Println("Another one bites the dust")
}

func (m* Manager) MarkTask (i int) {
	if i < 0 || i >= len(m.Tasks) {
		fmt.Println("Index out of bounds >:|")
		return
	}
	m.Tasks[i].MarkDone()
}

func (m* Manager) Save (filename string) {
	data, err := json.MarshalIndent(m.Tasks, "", "  ")
	if err!=nil {
		fmt.Println("Error saving tasks @_@")
		return
	}
	err = os.WriteFile(filename, data, 0644)
	if err != nil {
		fmt.Println("Error writing file @_@")
	}
}

func (m* Manager) Load (filename string) {
	data, err := os.ReadFile(filename)
	if err!=nil {
		if os.IsNotExist(err) {
			m.Tasks = []Task{}
			return
		}
		fmt.Println("Error reading file @_@")
		return
	}
	err = json.Unmarshal(data, &m.Tasks)
	if err!=nil {
		fmt.Println("Error decoding json @_@")
	}
}