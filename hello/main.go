package main

import "fmt"


// func main() {
// 	name := "Zainab"
// 	age := 18
	
// 	if age >= 20 {
// 		fmt.Println(name, "is in their twenties or older")
// 	} else if age == 18 {
// 		fmt.Println(name, "is old enough to be an adult")
// 	} else {
// 		fmt.Println(name, "is not yet 20")
// 	}	
// }

// func main() {
// 	for i := 5; i >= 1; i-- {
// 		fmt.Println("Lesson", i)
// 	}
// }

// func greet(name string, age int ) {
// 	fmt.Println("Hello,", name, age)
// }

// func main () {
// 	greet("zainab", 18)
	
// }

// func add(a int, b int) int{
// 	return a + b
// }

// func main(){
// 	total := add(2, 3)
// 	fmt.Println("Total: ", total)
// }

// func birthYear(currentYear int, age int) int{
// 	return currentYear - age
// }

// func main(){
// 	age := 18
// 	year := birthYear(2026, age)
// 	fmt.Println("Birth Year: ", year)
// }

// func main() {
// 	lessons := []string{"variables", "loops", "functions"}

// 	// fmt.Println(lessons)
// 	// fmt.Println(lessons[0])
// 	// fmt.Println(len(lessons))

// 	// lessons = append(lessons, "slices")
// 	// fmt.Println(lessons)
// 	fmt.Println(lessons[0], lessons[1], lessons[2])
// }

func main(){
	lessons := []string{"variables", "loops", "functions", "slices"}

	for i, lesson := range lessons {
		fmt.Println((i + 1), lesson)
	}
}