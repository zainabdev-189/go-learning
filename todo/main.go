package main

import "fmt"

func main(){
	tasks := []string{"Learn Go", "Push to GitHub", "Build a project"}

	for i, task := range tasks {
		fmt.Println((i + 1), task)
	}
}