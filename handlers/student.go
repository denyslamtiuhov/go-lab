package handlers

import (
	"encoding/json"
	"net/http"

	"lab3/models"
	"lab3/service"
)

var studentService = service.NewStudentService()

// POST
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

// GET всі
func GetStudents(w http.ResponseWriter, r *http.Request) {
	students := studentService.GetStudents()

	var response []models.StudentResponse

	for _, s := range students {
		avg := studentService.CalculateAverage(s)

		response = append(response, models.StudentResponse{
			Name:     s.Name,
			Course:   s.Course,
			Subjects: s.Subjects,
			Average:  avg,
		})
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}

// GET найкращий
func GetBestStudent(w http.ResponseWriter, r *http.Request) {
	s := studentService.GetBestStudent()
	avg := studentService.CalculateAverage(s)

	response := models.StudentResponse{
		Name:     s.Name,
		Course:   s.Course,
		Subjects: s.Subjects,
		Average:  avg,
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}
