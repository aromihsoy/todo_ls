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
		fmt.Println("\nTask storage is empty")
	}
	read.ReadStorage(storage_task)
}
