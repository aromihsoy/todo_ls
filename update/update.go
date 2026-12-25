package update

import (
	"Todo_list/storage"
	"errors"
	"strconv"
)

func UpdateTask(number_task, new_task string) (string, error) {
	if number_task == "" {
		return "", errors.New("\033[31mError: The number cannot be empty, enter it again\033[0m\n")
	}

	number, err := strconv.Atoi(number_task)
	if err != nil {
		return "", errors.New("\033[31mError: Incorrect number\033[0m\n")
	}

	storage_task := storage.GetAll()

	if number-1 < 0 || number-1 >= len(storage_task) {
		return "", errors.New("\033[31mError: task not found\033[0m\n")
	}

	if new_task == "" {
		return "", errors.New("\033[31mError: Incorrect task name\033[0m\n")
	}

	if len(new_task) < 3 {
		return "", errors.New("\033[31mError: The task must be at least 3 characters long\033[0m\n")
	}

	storage.StorageUpdate(number-1, new_task)

	return "\n\033[32mTask successfully updated!\033[0m\n", nil

}
