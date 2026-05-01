// CRUD API
package main

import (
	"encoding/json"
	"log"
	"net/http"
	"strconv"
	"strings"
)

type Task struct {
	ID     int    `json:"id"`
	Title  string `json:"title"`
	Status string `json:"status"`
}

var tasks = []Task{}
var nextID = 1

// Получить все задачи
func getTasks(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	//json.NewEncoder(w).Encode(tasks)
	encoder := json.NewEncoder(w)
	encoder.SetIndent("", " ") //добавляет форматирование
	encoder.Encode(tasks)
}

// Создать новую задачу
func createTask(w http.ResponseWriter, r *http.Request) {
	var task Task
	err := json.NewDecoder(r.Body).Decode(&task)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	if strings.TrimSpace(task.Title) == "" {
		http.Error(w, "Title is required", http.StatusBadRequest)
		return
	}

	// если статус не передали - ставим default
	if task.Status == "" {
		task.Status = "new"
	}
	if !isValidStatus(task.Status) {
		http.Error(w, "Invalid status", http.StatusBadRequest)
		return
	}
	task.ID = nextID
	nextID++
	tasks = append(tasks, task)

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(task)
}

// Получить задачу по ID
func getTaskByID(w http.ResponseWriter, r *http.Request) {
	idStr := strings.TrimPrefix(r.URL.Path, "/tasks/")
	id, _ := strconv.Atoi(idStr)

	for _, task := range tasks {
		if task.ID == id {
			json.NewEncoder(w).Encode(task)
			return
		}
	}
	http.NotFound(w, r)
}

// Удалить задачу
func deleteTask(w http.ResponseWriter, r *http.Request) {
	idStr := strings.TrimPrefix(r.URL.Path, "/tasks/")
	id, _ := strconv.Atoi(idStr)

	for i, task := range tasks {
		if task.ID == id {
			tasks = append(tasks[:i], tasks[i+1:]...)
			w.WriteHeader(http.StatusNoContent)
			return
		}
	}
	http.NotFound(w, r)
}

// изменение состояния задачи (подправить текстовку)
func updateTask(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	idStr := strings.TrimPrefix(r.URL.Path, "/tasks/")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		http.Error(w, "Invalid task ID", http.StatusBadRequest)
		return
	}
	var updatedTask Task
	if err := json.NewDecoder(r.Body).Decode(&updatedTask); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	if strings.TrimSpace(updatedTask.Title) == "" {
		http.Error(w, "Title is requested", http.StatusBadRequest)
		return
	}
	if !isValidStatus(updatedTask.Status) {
		http.Error(w, "Invalid status", http.StatusBadRequest)
		return
	}
	for i, task := range tasks {
		if task.ID == id {
			updatedTask.ID = id //сохранаем ID
			tasks[i] = updatedTask
			json.NewEncoder(w).Encode(updatedTask)
			return
		}
	}
	http.NotFound(w, r)
}

// добавляем статусы задач в фиксированном значении
func isValidStatus(status string) bool {
	switch status {
	case "new", "in_progress", "done":
		return true
	default:
		return false
	}
}

func main() {
	//tasks	➡️ список и создание
	http.HandleFunc("/tasks", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/tasks" {
			http.NotFound(w, r)
			return

		}

		switch r.Method {
		case http.MethodGet:
			getTasks(w, r)
		case http.MethodPost:
			createTask(w, r)

		default:
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		}
	})

	// /tasks/{id}
	http.HandleFunc("/tasks/", func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodGet:
			getTaskByID(w, r)
		case http.MethodDelete:
			deleteTask(w, r)
		case http.MethodPut:
			updateTask(w, r)
		default:
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		}
	})

	log.Println("Server started at :8081")
	log.Fatal(http.ListenAndServe(":8081", nil))
}
