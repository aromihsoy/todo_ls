package create

import (
	"Todo_list/storage"
	"errors"
)

func Сreate_task(task string) (string, error) {
	if task != "" {
		storage.StorageAdd(task)
		return "\nTask added successfully", nil
	}
	return "Incorrect task name, input again:\n", errors.New("Incorrect task name")
}
