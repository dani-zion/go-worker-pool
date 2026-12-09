# Worker Pool

A small Go example of the **worker pool** concurrency pattern. A fixed number of goroutines (workers) pull tasks from a shared buffered channel and process them concurrently. A `sync.WaitGroup` tracks when every task has finished.

## How it works

- **`Task` interface**: any type with a `Process()` method can be submitted to the pool.
- **Task types**, both of which simulate work with `time.Sleep`:
  - `EmailTask` logs an email send (~2s).
  - `ImageTask` logs an image being processed (~5s).
- **`WorkerPool`**: `Run()` creates a buffered channel, starts `NumWorkers` goroutines, sends every task into the channel, closes it, and blocks until all tasks are done.

`main.go` creates two email tasks and two image tasks and runs them on a pool of 2 workers.

## Project structure

```
.
├── go.mod           # Module definition
├── main.go          # Entry point: builds the tasks and runs the pool
└── worker-pool.go   # Task interface, task types, and the WorkerPool implementation
```

## Requirements

- Go 1.27.4 or later (as set in `go.mod`)

## Running

From the project root:

```sh
go run .
```

Or build a binary and run it:

```sh
go build -o worker-pool .
./worker-pool
```

### Example output

With 2 workers, the two email tasks run first (~2s) and the two image tasks run next (~5s). The whole run takes about 7 seconds instead of the 14 seconds it would take to run the tasks one after another. The order of log lines within each pair varies between runs.

```
2026/12/09 09:00:00 Sending email to: 1, Subject: Hello, Message: This is a test email.
2026/12/09 09:00:00 Sending email to: 2, Subject: Greetings, Message: This is another test email.
2026/12/09 09:00:02 Completed email task email: 2
2026/12/09 09:00:02 Completed email task email: 1
2026/12/09 09:00:02 Processing image task URL: http://example.com/image2.jpg
2026/12/09 09:00:02 Processing image task URL: http://example.com/image1.jpg
2026/12/09 09:00:07 Completed image task URL: http://example.com/image1.jpg
2026/12/09 09:00:07 Completed image task URL: http://example.com/image2.jpg
All tasks have been processed
```

## Adding a new task type

Write a type that implements `Process()`, then add instances of it to the `tasks` slice in `main.go`:

```go
type ReportTask struct {
	Name string
}

func (t *ReportTask) Process() {
	log.Printf("Generating report: %s", t.Name)
}
```
