package main

import (
	"log"
	"sync"
	"time"
)

type Task interface {
	Process()
}

type EmailTask struct {
	Email       int
	Subject     string
	MessageBody string
}

type ImageTask struct {
	ImageURL string
}

// Process Email task
func (t *EmailTask) Process() {
	log.Printf("Sending email to: %d, Subject: %s, Message: %s", t.Email, t.Subject, t.MessageBody)
	time.Sleep(2 * time.Second) // Simulate email sending delay
	log.Printf("Completed email task email: %d", t.Email)
}

// Process Image task
func (t *ImageTask) Process() {
	log.Printf("Processing image task URL: %s", t.ImageURL)
	time.Sleep(5 * time.Second) // Simulate image processing delay
	log.Printf("Completed image task URL: %s", t.ImageURL)
}

// Worker pool definition
type WorkerPool struct {
	chanTasks  chan Task
	Tasks      []Task
	NumWorkers int
	wg         sync.WaitGroup
}

// Execute tasks in the worker pool
func (wp *WorkerPool) worker() {
	for task := range wp.chanTasks {
		task.Process()
		wp.wg.Done()
	}
}

func (wp *WorkerPool) Run() {
	// Initialize the channel with a buffer size equal to the number of tasks
	wp.chanTasks = make(chan Task, len(wp.Tasks))

	// Start workers
	for i := 0; i < wp.NumWorkers; i++ {
		go wp.worker()
	}

	// Send tasks to the channel
	for _, task := range wp.Tasks {
		wp.wg.Add(1)
		wp.chanTasks <- task
	}
	close(wp.chanTasks)

	// Wait for all tasks to complete
	wp.wg.Wait()
}
