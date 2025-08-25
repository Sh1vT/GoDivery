package main

import (
	"fmt"
	"taskman/task"
	"os"
	"strconv"
)

func printUsage() {
	fmt.Println("Usage:")
	fmt.Println("  add <name> <priority>   - Add a new task")
	fmt.Println("  list                    - List all tasks")
	fmt.Println("  listp                   - List tasks by priority")
	fmt.Println("  mark <index>            - Toggle task as done/undone")
	fmt.Println("  del <index>             - Delete a task")
}

func main() {
	manager := task.Manager{}
	manager.Load("tasks.json")
	
	if len(os.Args)<2 {
		printUsage()
		return
	}

	cmd := os.Args[1]

	switch cmd {
	case "add":
		name := os.Args[2]
		priority := 0
		if len(os.Args)>=4 {
			p, err := strconv.Atoi(os.Args[3])
			if err==nil {
				priority=p
			}
		}
		manager.AddTask(name,priority)
		manager.Save("tasks.json")
	
	case "list":
		manager.ListTask()

	case "listp":
		manager.ListTaskByPriority()

	case "mark":
		if len(os.Args)>=3 {
			i, err := strconv.Atoi(os.Args[2])
			if err==nil {
				manager.MarkTask(i)
				manager.Save("tasks.json")
			}
		} else{
			fmt.Println("Enter the correct index to mark >:|")
		}
	
	case "del":
		if len(os.Args)>=3 {
			i, err := strconv.Atoi(os.Args[2])
			if err==nil {
				manager.DeleteTask(i)
				manager.Save("tasks.json")
			}
		} else{
			fmt.Println("Enter the correct index to mark >:|")
		}
	
	}
}