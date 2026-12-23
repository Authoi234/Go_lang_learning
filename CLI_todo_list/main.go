package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

func displayCommands() {
	fmt.Println("1. Add a Task")
	fmt.Println("2. List Tasks")
	fmt.Println("3. Mark a Task as Completed")
	fmt.Println("4. Delete a Task")
	fmt.Println("5. Exit")
}

func main() {
	var tasks []string
	reader := bufio.NewReader(os.Stdin)

	fmt.Println("CLI based To-Do App")
	displayCommands()

	for {

		fmt.Println("Enter your choice : ")
		input, _ := reader.ReadString('\n')
		input = strings.TrimSpace(input)
		choice, err := strconv.Atoi(input)
		if err != nil {
			fmt.Println("Invalid Input.")
		}

		switch choice {
		case 1:
			// Add Task
			fmt.Println("Please enter the task: ")
			task, _ := reader.ReadString('\n')
			task = strings.TrimSpace(task)
			tasks = append(tasks, task)
			fmt.Println("Task Added")
		case 2:
			// Show task List
			if len(tasks) == 0 {
				fmt.Println("No task Available")
			} else {
				fmt.Println("Your tasks: ")
				for index, task := range tasks {
					fmt.Printf("%d. %s\n", index+1, task)
				}
			}
		case 3:
			// Mark task as completed
			if len(tasks) == 0 {
				fmt.Println("No task Available")
			} else {
				fmt.Println("Enter task number to complete")
				taskIDString, _ := reader.ReadString('\n')
				taskIDString = strings.TrimSpace(taskIDString)
				taskID, err := strconv.Atoi(taskIDString)
				if err == nil && taskID > 0 && taskID <= len(tasks) {
					tasks[taskID-1] = "[+]" + tasks[taskID-1]
					fmt.Println("Task marked as completed.")
				} else {
					fmt.Println("Invalid Input.")
				}
			}
		case 4:
			// delete task
			if len(tasks) == 0 {
				fmt.Println("No task Available")
			} else {
				fmt.Println("Enter task number to delete")
				taskIDString, _ := reader.ReadString('\n')
				taskIDString = strings.TrimSpace(taskIDString)
				taskID, err := strconv.Atoi(taskIDString)
				if err == nil && taskID > 0 && taskID <= len(tasks) {
					tasks = append(tasks[:taskID-1], tasks[taskID:]...)
					fmt.Println("Task Deleted")
				} else {
					fmt.Println("Invalid Input.")
				}
			}
		case 5:
			fmt.Println("Exiting. Goodbye")
			os.Exit(1)
		default:
			fmt.Println("Invalid choice. Try Again.")

		}
	}

}
