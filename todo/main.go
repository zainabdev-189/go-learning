package main

import "fmt"

type Task struct {
	Title string
	Done bool
}


func main() {
	tasks := []Task{
		{Title: "Learn Go", Done: true},
		{Title: "Push to GitHub", Done: false},
		{Title: "Build a project", Done: false},
	}

	for i, task := range tasks {
		box := "[ ]"
		if (task.Done == true){
			box = "[x]"
		}
		fmt.Println((i + 1), box, task.Title)
	}


}