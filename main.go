package main

import (
	"Todo_list/create"
	"Todo_list/storage"
	"Todo_list/update"
	"bufio"
	"fmt"
	"os"
	"strings"
)

func main() {
	fmt.Println("Welcome to Todo List CLI!\n")
	scanner := bufio.NewScanner(os.Stdin)

	for {
		fmt.Println("Enter your command (create, read, update, delete):")

		//action
		if !scanner.Scan() {
			break
		}
		action := scanner.Text()
		action = strings.ToLower(action)

		switch action {
		case "create":
			for {
				fmt.Println("\nEnter task name:")

				if !scanner.Scan() {
					break
				}
				task := scanner.Text()

				res, err := create.Сreate_task(task)

				if err == nil {
					fmt.Println(res)
					break
				} else {
					fmt.Println(err)
				}
			}

		case "read":
			storage.StorageGetAll()

		case "update":
			fmt.Println("To find number task, enter 'read' in command\n")

			for {
				fmt.Println("Enter number task for her update:")

				if !scanner.Scan() {
					break
				}
				number_task := scanner.Text()

				fmt.Println("Enter new task:")

				if !scanner.Scan() {
					break
				}
				new_task := scanner.Text()

				res, err := update.UpdateTask(number_task, new_task)

				if err == nil {
					fmt.Println(res)
					break
				} else {
					fmt.Println(err)
				}
			}

		case "delete":
			fmt.Print("")
		}
	}
}
