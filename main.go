package main

import (
	"fmt"
)

func main() {
	// Create new tasks
	tasks := []Task{
		&EmailTask{Email: 1, Subject: "Hello", MessageBody: "This is a test email."},
		&EmailTask{Email: 2, Subject: "Greetings", MessageBody: "This is another test email."},
		&ImageTask{ImageURL: "http://example.com/image1.jpg"},
		&ImageTask{ImageURL: "http://example.com/image2.jpg"},
	}

	// Create a worker pool with 5 workers
	workerPool := &WorkerPool{
		Tasks:      tasks,
		NumWorkers: 2,
	}

	// Run the worker pool in a separate goroutine
	workerPool.Run()

	// Wait all tasks to complete
	workerPool.wg.Wait()
	fmt.Println("All tasks have been processed")
}
