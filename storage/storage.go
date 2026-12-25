package storage

import (
	"Todo_list/read"
	"fmt"
)

var storage_task []string

func StorageAdd(task string) {
	storage_task = append(storage_task, task)
}

func StorageGetAll() {
	if len(storage_task) == 0 {
		fmt.Println("\n\033[31mError: Task storage is empty\033[0m\n")
	}
	read.ReadStorage(storage_task)
}

func GetAll() []string {
	return storage_task
}

func StorageUpdate(index int, newText string) {
	storage_task[index] = newText
}

func StorageDeleteTask(index int) {
	storage_task = append(storage_task[:index], storage_task[index+1:]...)
}
