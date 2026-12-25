package read

import (
	"fmt"
	"time"
)

func ReadStorage(storage_task []string) {
	for index, task := range storage_task {
		fmt.Printf("%d: %s\n", index+1, task)
		time.Sleep(200 * time.Millisecond)
	}
}
