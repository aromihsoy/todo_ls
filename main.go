package main

import (
	"Todo_list/create"
	"Todo_list/delete"
	"Todo_list/read"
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
		fmt.Println("Enter your command (create, read, update, delete, exit):")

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

				res, err := create.Create_task(task)

				if err == nil {
					fmt.Println(res)
					break
				} else {
					fmt.Println(err)
				}
			}

		case "read":
			storage_task := storage.GetAll()

			if len(storage_task) == 0 {
				fmt.Println("\n\033[31mStorage task is empty\033[0m\n")
				continue
			}

			read.ReadStorage(storage_task)

		case "update":
			if len(storage.GetAll()) == 0 {
				fmt.Println("\n\033[31mStorage task is empty\033[0m\n")
				continue
			}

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
			if len(storage.GetAll()) == 0 {
				fmt.Println("\n\033[31mStorage task is empty\033[0m\n")
				continue
			}

			fmt.Println("To find number task, enter 'read' in command\n")

			for {
				fmt.Println("Enter number task for her delete:")

				if !scanner.Scan() {
					break
				}
				number_task := scanner.Text()

				res, err := delete.DeleteTask(number_task)

				if err == nil {
					fmt.Println(res)
					break
				} else {
					fmt.Println(err)
				}
			}

		case "exit":
			fmt.Println("\n\033[32mHave a good day!\033[0m\n")
			return

		default:
			fmt.Println("\n\033[31mInvalid command! Please, try again!\033[0m\n")
		}
	}
}
