package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

func displayCommands() {
	fmt.Println("Commands")
	fmt.Println("1. Add a Task")
	fmt.Println("2. List Tasks")
	fmt.Println("3. Mark a Task as Completed")
	fmt.Println("4. Delete a Task")
	fmt.Println("5. Exit")
}

func getChoice(reader *bufio.Reader) (int, error) {
	input, err := reader.ReadString('\n')
	if err != nil {
		fmt.Println("Error getting choice")
	}
	input = strings.TrimSpace(input)
	return strconv.Atoi(input)
}

func getTaskName(reader *bufio.Reader) string {
	task, err := reader.ReadString('\n')
	if err != nil {
		fmt.Println("Error getting task name")
	}
	return strings.TrimSpace(task)
}

func markTaskCompleted(tasks []string, taskID int) ([]string, bool) {
	if taskID > 0 && taskID <= len(tasks) {
		tasks[taskID-1] = "[+] " + tasks[taskID-1]
		fmt.Println("Task marked as completed.")
		return tasks, true
	} else {
		fmt.Println("Invalid Input.")
		return tasks, false
	}
}

func deleteTask(tasks []string, taskID int) ([]string, bool) {
	if taskID > 0 && taskID <= len(tasks) {
		tasks = append(tasks[:taskID-1], tasks[taskID:]...)
		fmt.Println("Task Deleted")
		return tasks, true
	} else {
		fmt.Println("Invalid Input.")
		return tasks, false
	}
}

func showTasks(tasks []string) {
	if len(tasks) == 0 {
		fmt.Println("No task Available")
	} else {
		fmt.Println("Your tasks: ")
		for index, task := range tasks {
			fmt.Printf("%d. %s\n", index+1, task)
		}
	}
}

func main() {
	var tasks []string
	reader := bufio.NewReader(os.Stdin)

	fmt.Println("CLI based To-Do App")

	for {
		displayCommands()
		fmt.Println("Enter your choice : ")

		choice, err := getChoice(reader)
		if err != nil {
			fmt.Println("Error getting choice")
		}

		switch choice {
		case 1:
			fmt.Println("Please enter the task: ")
			tasks = append(tasks, getTaskName(reader))
			fmt.Println("Task Added")

		case 2:
			showTasks(tasks)

		case 3:
			if len(tasks) == 0 {
				fmt.Println("No task Available")
			} else {
				fmt.Println("Enter task number to complete")

				taskID, err := getChoice(reader)
				if err != nil {
					fmt.Println("Error getting task id")
				}

				tasks, _ = markTaskCompleted(tasks, taskID)
			}

		case 4:
			if len(tasks) == 0 {
				fmt.Println("No task Available")
			} else {
				fmt.Println("Enter task number to delete")

				taskID, err := getChoice(reader)
				if err != nil {
					fmt.Println("Error getting task id")
				}

				tasks, _ = deleteTask(tasks, taskID)
			}

		case 5:
			fmt.Println("Exiting. Goodbye")
			os.Exit(1)

		default:
			fmt.Println("Invalid choice. Try Again.")
		}
	}

}
