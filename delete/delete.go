package delete

import (
	"Todo_list/storage"
	"errors"
	"strconv"
)

func DeleteTask(number_task string) (string, error) {
	if number_task == "" {
		return "", errors.New("\033[31mError: The number cannot be empty, enter it again\033[0m\n")
	}

	number, err := strconv.Atoi(number_task)
	if err != nil {
		return "", errors.New("\033[31mError: Incorrect number\033[0m\n")
	}

	number = number - 1

	storage_task := storage.GetAll()

	if number >= 0 && number < len(storage_task) {
		storage.StorageDeleteTask(number)
		return "\n\033[32mTask successfully deleted!\033[0m\n", nil
	}

	return "", errors.New("\033[31mError: Task not found\033[0m\n")
}
