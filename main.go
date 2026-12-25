package main

import (
	"Todo_list/create"
	"Todo_list/storage"
	"bufio"
	"fmt"
	"os"
	"strings"
)

func main() {
	fmt.Println("Welcome to Todo List CLI!")
	for {
		fmt.Println("\nEnter your command (create, read, update, delete):")

		//action
		action_scanner := bufio.NewScanner(os.Stdin)
		action_scanner.Scan()
		action := action_scanner.Text()
		strings.ToLower(action)

		switch action {
		case "create":
			for {
				fmt.Println("\nEnter task name:")
				task_scanner := bufio.NewScanner(os.Stdin)
				task_scanner.Scan()
				task := task_scanner.Text()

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
			fmt.Print("")

		case "delete":
			fmt.Print("")
		}
	}
}
