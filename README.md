# Todo List (CLI)

Console task manager written in Go with in-memory storage.

## Run
go run main.go

## Project Structure
- main.go — entry point, menu loop, I/O handling
- storage/ — task model, in-memory slice, and basic CRUD operations
- create/ — task validation and creation logic
- read/ — task retrieval and formatting logic
- update/ — task update logic
- delete/ — task deletion logic

## Commands
- create — add a new task
- read — list all tasks
- update — edit an existing task
- delete — remove a task
- exit — quit the application

## Limitations & TODO
- Data is stored in memory (resets on restart)
