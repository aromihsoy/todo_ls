package create

import (
	"Todo_list/storage"
	"errors"
)

func Сreate_task(task string) (string, error) {
	if task != "" {
		storage.StorageAdd(task)
		return "\n\033[32mTask added successfully\033[0m\n", nil
	}
	return "", errors.New("\033[31mError: Incorrect task name\033[0m\n")
}
