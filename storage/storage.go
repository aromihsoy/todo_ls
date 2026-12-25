package storage

var storage_task []string

func StorageAdd(task string) {
	storage_task = append(storage_task, task)
}
