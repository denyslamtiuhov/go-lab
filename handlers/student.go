package handlers

import (
	"encoding/json"
	"net/http"

	"lab3/models"
	"lab3/service"
)

// створюємо service
var studentService = service.NewStudentService()

// POST /student
func CreateStudent(w http.ResponseWriter, r *http.Request) {
	var student models.Student

	err := json.NewDecoder(r.Body).Decode(&student)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	result := studentService.AddStudent(student)

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(result)
}

// GET /students
func GetStudents(w http.ResponseWriter, r *http.Request) {
	result := studentService.GetStudents()

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(result)
}
